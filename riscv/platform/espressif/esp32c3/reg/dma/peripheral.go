//go:build riscv && rv32 && rv32imc && esp32c3

package dma

import (
	"unsafe"
	"volatile"
)

var (
	Dma = (*_dma)(unsafe.Pointer(uintptr(0x6003f000)))
)

type _dma struct {
	Intrawch            [3]RegisterIntrawchType
	Intclrch            [3]RegisterIntclrchType
	_                   [12]byte
	Intstch2            RegisterIntstch2Type
	_                   [24]byte
	Ahbtest             RegisterAhbtestType
	Miscconf            RegisterMiscconfType
	Date                RegisterDateType
	_                   [36]byte
	Inconf0ch           [3]RegisterInconf0chType
	Inpopch0            RegisterInpopch0Type
	Inlinkch            [3]RegisterInlinkchType
	Inerreofdesaddrch0  RegisterInerreofdesaddrch0Type
	Indscrch0           RegisterIndscrch0Type
	Indscrbf0ch         [3]RegisterIndscrbf0chType
	Inperiselch         [3]RegisterInperiselchType
	_                   [36]byte
	Outconf0ch          [3]RegisterOutconf0chType
	Outpushch0          RegisterOutpushch0Type
	Outlinkch           [3]RegisterOutlinkchType
	Outeofbfrdesaddrch0 RegisterOuteofbfrdesaddrch0Type
	Outdscrch0          RegisterOutdscrch0Type
	Outdscrbf0ch0       RegisterOutdscrbf0ch0Type
	Outdscrbf1ch0       RegisterOutdscrbf1ch0Type
	Outprich            [3]RegisterOutprichType
	_                   [44]byte
	Inconf1ch1          RegisterInconf1ch1Type
	Infifostatusch1     RegisterInfifostatusch1Type
	Inpopch1            RegisterInpopch1Type
	_                   [4]byte
	Instatech1          RegisterInstatech1Type
	Insuceofdesaddrch1  RegisterInsuceofdesaddrch1Type
	Inerreofdesaddrch1  RegisterInerreofdesaddrch1Type
	Indscrch1           RegisterIndscrch1Type
	_                   [4]byte
	Indscrbf1ch1        RegisterIndscrbf1ch1Type
	_                   [60]byte
	Outfifostatusch1    RegisterOutfifostatusch1Type
	Outpushch1          RegisterOutpushch1Type
	_                   [4]byte
	Outstatech1         RegisterOutstatech1Type
	_                   [4]byte
	Outeofbfrdesaddrch1 RegisterOuteofbfrdesaddrch1Type
	Outdscrch1          RegisterOutdscrch1Type
	Outdscrbf0ch1       RegisterOutdscrbf0ch1Type
	Outdscrbf1ch1       RegisterOutdscrbf1ch1Type
	_                   [56]byte
	Inconf1ch2          RegisterInconf1ch2Type
	Infifostatusch2     RegisterInfifostatusch2Type
	Inpopch2            RegisterInpopch2Type
	_                   [4]byte
	Instatech2          RegisterInstatech2Type
	Insuceofdesaddrch2  RegisterInsuceofdesaddrch2Type
	Inerreofdesaddrch2  RegisterInerreofdesaddrch2Type
	Indscrch2           RegisterIndscrch2Type
	_                   [4]byte
	Indscrbf1ch2        RegisterIndscrbf1ch2Type
	_                   [60]byte
	Outfifostatusch2    RegisterOutfifostatusch2Type
	Outpushch2          RegisterOutpushch2Type
	_                   [4]byte
	Outstatech2         RegisterOutstatech2Type
	_                   [4]byte
	Outeofbfrdesaddrch2 RegisterOuteofbfrdesaddrch2Type
	Outdscrch2          RegisterOutdscrch2Type
	Outdscrbf0ch2       RegisterOutdscrbf0ch2Type
	Outdscrbf1ch2       RegisterOutdscrbf1ch2Type
}

func (p *_dma) Intstch0() *RegisterIntstch0Type {
	return (*RegisterIntstch0Type)(unsafe.Add(unsafe.Pointer(p), 0x4))
}

func (p *_dma) Intenach() *RegisterIntenachType {
	return (*RegisterIntenachType)(unsafe.Add(unsafe.Pointer(p), 0x8))
}

func (p *_dma) Intstch1() *RegisterIntstch1Type {
	return (*RegisterIntstch1Type)(unsafe.Add(unsafe.Pointer(p), 0x14))
}

func (p *_dma) Inconf1ch0() *RegisterInconf1ch0Type {
	return (*RegisterInconf1ch0Type)(unsafe.Add(unsafe.Pointer(p), 0x74))
}

func (p *_dma) Infifostatusch0() *RegisterInfifostatusch0Type {
	return (*RegisterInfifostatusch0Type)(unsafe.Add(unsafe.Pointer(p), 0x78))
}

func (p *_dma) Instatech0() *RegisterInstatech0Type {
	return (*RegisterInstatech0Type)(unsafe.Add(unsafe.Pointer(p), 0x84))
}

func (p *_dma) Insuceofdesaddrch0() *RegisterInsuceofdesaddrch0Type {
	return (*RegisterInsuceofdesaddrch0Type)(unsafe.Add(unsafe.Pointer(p), 0x88))
}

func (p *_dma) Indscrbf1ch0() *RegisterIndscrbf1ch0Type {
	return (*RegisterIndscrbf1ch0Type)(unsafe.Add(unsafe.Pointer(p), 0x98))
}

func (p *_dma) Inprich() *RegisterInprichType {
	return (*RegisterInprichType)(unsafe.Add(unsafe.Pointer(p), 0x9c))
}

func (p *_dma) Outconf1ch() *RegisterOutconf1chType {
	return (*RegisterOutconf1chType)(unsafe.Add(unsafe.Pointer(p), 0xd4))
}

func (p *_dma) Outfifostatusch0() *RegisterOutfifostatusch0Type {
	return (*RegisterOutfifostatusch0Type)(unsafe.Add(unsafe.Pointer(p), 0xd8))
}

func (p *_dma) Outstatech0() *RegisterOutstatech0Type {
	return (*RegisterOutstatech0Type)(unsafe.Add(unsafe.Pointer(p), 0xe4))
}

func (p *_dma) Outeofdesaddrch() *RegisterOuteofdesaddrchType {
	return (*RegisterOuteofdesaddrchType)(unsafe.Add(unsafe.Pointer(p), 0xe8))
}

func (p *_dma) Outperiselch() *RegisterOutperiselchType {
	return (*RegisterOutperiselchType)(unsafe.Add(unsafe.Pointer(p), 0x100))
}

// RegisterIntrawchType DMA_INT_RAW_CH%s_REG.
type RegisterIntrawchType uint32

func (r *RegisterIntrawchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntrawchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntrawchType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntrawchType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIntrawchType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntrawchFieldIndoneShift = 0
	RegisterIntrawchFieldIndoneMask  = 0x1
)

// GetIndone The raw interrupt bit turns to high level when the last data pointed by one inlink descriptor has been received for Rx channel 0.
func (r *RegisterIntrawchType) GetIndone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawchFieldIndoneMask) != 0
}

// ClearIndone The raw interrupt bit turns to high level when the last data pointed by one inlink descriptor has been received for Rx channel 0.
//
// ClearIndone clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawchType) ClearIndone() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawchFieldIndoneMask)
}

const (
	RegisterIntrawchFieldInsuceofShift = 1
	RegisterIntrawchFieldInsuceofMask  = 0x2
)

// GetInsuceof The raw interrupt bit turns to high level when the last data pointed by one inlink descriptor has been received for Rx channel 0. For UHCI0, the raw interrupt bit turns to high level when the last data pointed by one inlink descriptor has been received and no data error is detected for Rx channel 0.
func (r *RegisterIntrawchType) GetInsuceof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawchFieldInsuceofMask) != 0
}

// ClearInsuceof The raw interrupt bit turns to high level when the last data pointed by one inlink descriptor has been received for Rx channel 0. For UHCI0, the raw interrupt bit turns to high level when the last data pointed by one inlink descriptor has been received and no data error is detected for Rx channel 0.
//
// ClearInsuceof clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawchType) ClearInsuceof() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawchFieldInsuceofMask)
}

const (
	RegisterIntrawchFieldInerreofShift = 2
	RegisterIntrawchFieldInerreofMask  = 0x4
)

// GetInerreof The raw interrupt bit turns to high level when data error is detected only in the case that the peripheral is UHCI0 for Rx channel 0. For other peripherals, this raw interrupt is reserved.
func (r *RegisterIntrawchType) GetInerreof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawchFieldInerreofMask) != 0
}

// ClearInerreof The raw interrupt bit turns to high level when data error is detected only in the case that the peripheral is UHCI0 for Rx channel 0. For other peripherals, this raw interrupt is reserved.
//
// ClearInerreof clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawchType) ClearInerreof() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawchFieldInerreofMask)
}

const (
	RegisterIntrawchFieldOutdoneShift = 3
	RegisterIntrawchFieldOutdoneMask  = 0x8
)

// GetOutdone The raw interrupt bit turns to high level when the last data pointed by one outlink descriptor has been transmitted to peripherals for Tx channel 0.
func (r *RegisterIntrawchType) GetOutdone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawchFieldOutdoneMask) != 0
}

// ClearOutdone The raw interrupt bit turns to high level when the last data pointed by one outlink descriptor has been transmitted to peripherals for Tx channel 0.
//
// ClearOutdone clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawchType) ClearOutdone() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawchFieldOutdoneMask)
}

const (
	RegisterIntrawchFieldOuteofShift = 4
	RegisterIntrawchFieldOuteofMask  = 0x10
)

// GetOuteof The raw interrupt bit turns to high level when the last data pointed by one outlink descriptor has been read from memory for Tx channel 0.
func (r *RegisterIntrawchType) GetOuteof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawchFieldOuteofMask) != 0
}

// ClearOuteof The raw interrupt bit turns to high level when the last data pointed by one outlink descriptor has been read from memory for Tx channel 0.
//
// ClearOuteof clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawchType) ClearOuteof() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawchFieldOuteofMask)
}

const (
	RegisterIntrawchFieldIndscrerrShift = 5
	RegisterIntrawchFieldIndscrerrMask  = 0x20
)

// GetIndscrerr The raw interrupt bit turns to high level when detecting inlink descriptor error, including owner error, the second and third word error of inlink descriptor for Rx channel 0.
func (r *RegisterIntrawchType) GetIndscrerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawchFieldIndscrerrMask) != 0
}

// ClearIndscrerr The raw interrupt bit turns to high level when detecting inlink descriptor error, including owner error, the second and third word error of inlink descriptor for Rx channel 0.
//
// ClearIndscrerr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawchType) ClearIndscrerr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawchFieldIndscrerrMask)
}

const (
	RegisterIntrawchFieldOutdscrerrShift = 6
	RegisterIntrawchFieldOutdscrerrMask  = 0x40
)

// GetOutdscrerr The raw interrupt bit turns to high level when detecting outlink descriptor error, including owner error, the second and third word error of outlink descriptor for Tx channel 0.
func (r *RegisterIntrawchType) GetOutdscrerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawchFieldOutdscrerrMask) != 0
}

// ClearOutdscrerr The raw interrupt bit turns to high level when detecting outlink descriptor error, including owner error, the second and third word error of outlink descriptor for Tx channel 0.
//
// ClearOutdscrerr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawchType) ClearOutdscrerr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawchFieldOutdscrerrMask)
}

const (
	RegisterIntrawchFieldIndscremptyShift = 7
	RegisterIntrawchFieldIndscremptyMask  = 0x80
)

// GetIndscrempty The raw interrupt bit turns to high level when Rx buffer pointed by inlink is full and receiving data is not completed, but there is no more inlink for Rx channel 0.
func (r *RegisterIntrawchType) GetIndscrempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawchFieldIndscremptyMask) != 0
}

// ClearIndscrempty The raw interrupt bit turns to high level when Rx buffer pointed by inlink is full and receiving data is not completed, but there is no more inlink for Rx channel 0.
//
// ClearIndscrempty clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawchType) ClearIndscrempty() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawchFieldIndscremptyMask)
}

const (
	RegisterIntrawchFieldOuttotaleofShift = 8
	RegisterIntrawchFieldOuttotaleofMask  = 0x100
)

// GetOuttotaleof The raw interrupt bit turns to high level when data corresponding a outlink (includes one link descriptor or few link descriptors) is transmitted out for Tx channel 0.
func (r *RegisterIntrawchType) GetOuttotaleof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawchFieldOuttotaleofMask) != 0
}

// ClearOuttotaleof The raw interrupt bit turns to high level when data corresponding a outlink (includes one link descriptor or few link descriptors) is transmitted out for Tx channel 0.
//
// ClearOuttotaleof clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawchType) ClearOuttotaleof() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawchFieldOuttotaleofMask)
}

const (
	RegisterIntrawchFieldInfifoovfShift = 9
	RegisterIntrawchFieldInfifoovfMask  = 0x200
)

// GetInfifoovf This raw interrupt bit turns to high level when level 1 fifo of Rx channel 0 is overflow.
func (r *RegisterIntrawchType) GetInfifoovf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawchFieldInfifoovfMask) != 0
}

// ClearInfifoovf This raw interrupt bit turns to high level when level 1 fifo of Rx channel 0 is overflow.
//
// ClearInfifoovf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawchType) ClearInfifoovf() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawchFieldInfifoovfMask)
}

const (
	RegisterIntrawchFieldInfifoudfShift = 10
	RegisterIntrawchFieldInfifoudfMask  = 0x400
)

// GetInfifoudf This raw interrupt bit turns to high level when level 1 fifo of Rx channel 0 is underflow.
func (r *RegisterIntrawchType) GetInfifoudf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawchFieldInfifoudfMask) != 0
}

// ClearInfifoudf This raw interrupt bit turns to high level when level 1 fifo of Rx channel 0 is underflow.
//
// ClearInfifoudf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawchType) ClearInfifoudf() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawchFieldInfifoudfMask)
}

const (
	RegisterIntrawchFieldOutfifoovfShift = 11
	RegisterIntrawchFieldOutfifoovfMask  = 0x800
)

// GetOutfifoovf This raw interrupt bit turns to high level when level 1 fifo of Tx channel 0 is overflow.
func (r *RegisterIntrawchType) GetOutfifoovf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawchFieldOutfifoovfMask) != 0
}

// ClearOutfifoovf This raw interrupt bit turns to high level when level 1 fifo of Tx channel 0 is overflow.
//
// ClearOutfifoovf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawchType) ClearOutfifoovf() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawchFieldOutfifoovfMask)
}

const (
	RegisterIntrawchFieldOutfifoudfShift = 12
	RegisterIntrawchFieldOutfifoudfMask  = 0x1000
)

// GetOutfifoudf This raw interrupt bit turns to high level when level 1 fifo of Tx channel 0 is underflow.
func (r *RegisterIntrawchType) GetOutfifoudf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawchFieldOutfifoudfMask) != 0
}

// ClearOutfifoudf This raw interrupt bit turns to high level when level 1 fifo of Tx channel 0 is underflow.
//
// ClearOutfifoudf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawchType) ClearOutfifoudf() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawchFieldOutfifoudfMask)
}

// RegisterIntstch0Type DMA_INT_ST_CH0_REG.
type RegisterIntstch0Type uint32

func (r *RegisterIntstch0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntstch0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntstch0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntstch0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntstch0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntstch0FieldIndoneShift = 0
	RegisterIntstch0FieldIndoneMask  = 0x1
)

// GetIndone The raw interrupt status bit for the IN_DONE_CH_INT interrupt.
func (r *RegisterIntstch0Type) GetIndone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstch0FieldIndoneMask) != 0
}

const (
	RegisterIntstch0FieldInsuceofShift = 1
	RegisterIntstch0FieldInsuceofMask  = 0x2
)

// GetInsuceof The raw interrupt status bit for the IN_SUC_EOF_CH_INT interrupt.
func (r *RegisterIntstch0Type) GetInsuceof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstch0FieldInsuceofMask) != 0
}

const (
	RegisterIntstch0FieldInerreofShift = 2
	RegisterIntstch0FieldInerreofMask  = 0x4
)

// GetInerreof The raw interrupt status bit for the IN_ERR_EOF_CH_INT interrupt.
func (r *RegisterIntstch0Type) GetInerreof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstch0FieldInerreofMask) != 0
}

const (
	RegisterIntstch0FieldOutdoneShift = 3
	RegisterIntstch0FieldOutdoneMask  = 0x8
)

// GetOutdone The raw interrupt status bit for the OUT_DONE_CH_INT interrupt.
func (r *RegisterIntstch0Type) GetOutdone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstch0FieldOutdoneMask) != 0
}

const (
	RegisterIntstch0FieldOuteofShift = 4
	RegisterIntstch0FieldOuteofMask  = 0x10
)

// GetOuteof The raw interrupt status bit for the OUT_EOF_CH_INT interrupt.
func (r *RegisterIntstch0Type) GetOuteof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstch0FieldOuteofMask) != 0
}

const (
	RegisterIntstch0FieldIndscrerrShift = 5
	RegisterIntstch0FieldIndscrerrMask  = 0x20
)

// GetIndscrerr The raw interrupt status bit for the IN_DSCR_ERR_CH_INT interrupt.
func (r *RegisterIntstch0Type) GetIndscrerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstch0FieldIndscrerrMask) != 0
}

const (
	RegisterIntstch0FieldOutdscrerrShift = 6
	RegisterIntstch0FieldOutdscrerrMask  = 0x40
)

// GetOutdscrerr The raw interrupt status bit for the OUT_DSCR_ERR_CH_INT interrupt.
func (r *RegisterIntstch0Type) GetOutdscrerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstch0FieldOutdscrerrMask) != 0
}

const (
	RegisterIntstch0FieldIndscremptyShift = 7
	RegisterIntstch0FieldIndscremptyMask  = 0x80
)

// GetIndscrempty The raw interrupt status bit for the IN_DSCR_EMPTY_CH_INT interrupt.
func (r *RegisterIntstch0Type) GetIndscrempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstch0FieldIndscremptyMask) != 0
}

const (
	RegisterIntstch0FieldOuttotaleofShift = 8
	RegisterIntstch0FieldOuttotaleofMask  = 0x100
)

// GetOuttotaleof The raw interrupt status bit for the OUT_TOTAL_EOF_CH_INT interrupt.
func (r *RegisterIntstch0Type) GetOuttotaleof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstch0FieldOuttotaleofMask) != 0
}

const (
	RegisterIntstch0FieldInfifoovfShift = 9
	RegisterIntstch0FieldInfifoovfMask  = 0x200
)

// GetInfifoovf The raw interrupt status bit for the INFIFO_OVF_L1_CH_INT interrupt.
func (r *RegisterIntstch0Type) GetInfifoovf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstch0FieldInfifoovfMask) != 0
}

const (
	RegisterIntstch0FieldInfifoudfShift = 10
	RegisterIntstch0FieldInfifoudfMask  = 0x400
)

// GetInfifoudf The raw interrupt status bit for the INFIFO_UDF_L1_CH_INT interrupt.
func (r *RegisterIntstch0Type) GetInfifoudf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstch0FieldInfifoudfMask) != 0
}

const (
	RegisterIntstch0FieldOutfifoovfShift = 11
	RegisterIntstch0FieldOutfifoovfMask  = 0x800
)

// GetOutfifoovf The raw interrupt status bit for the OUTFIFO_OVF_L1_CH_INT interrupt.
func (r *RegisterIntstch0Type) GetOutfifoovf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstch0FieldOutfifoovfMask) != 0
}

const (
	RegisterIntstch0FieldOutfifoudfShift = 12
	RegisterIntstch0FieldOutfifoudfMask  = 0x1000
)

// GetOutfifoudf The raw interrupt status bit for the OUTFIFO_UDF_L1_CH_INT interrupt.
func (r *RegisterIntstch0Type) GetOutfifoudf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstch0FieldOutfifoudfMask) != 0
}

// RegisterIntenachType DMA_INT_ENA_CH%s_REG.
type RegisterIntenachType uint32

func (r *RegisterIntenachType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntenachType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntenachType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntenachType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntenachType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntenachFieldIndoneShift = 0
	RegisterIntenachFieldIndoneMask  = 0x1
)

// GetIndone The interrupt enable bit for the IN_DONE_CH_INT interrupt.
func (r *RegisterIntenachType) GetIndone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenachFieldIndoneMask) != 0
}

// SetIndone The interrupt enable bit for the IN_DONE_CH_INT interrupt.
func (r *RegisterIntenachType) SetIndone(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenachFieldIndoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenachFieldIndoneMask)
	}
}

const (
	RegisterIntenachFieldInsuceofShift = 1
	RegisterIntenachFieldInsuceofMask  = 0x2
)

// GetInsuceof The interrupt enable bit for the IN_SUC_EOF_CH_INT interrupt.
func (r *RegisterIntenachType) GetInsuceof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenachFieldInsuceofMask) != 0
}

// SetInsuceof The interrupt enable bit for the IN_SUC_EOF_CH_INT interrupt.
func (r *RegisterIntenachType) SetInsuceof(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenachFieldInsuceofMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenachFieldInsuceofMask)
	}
}

const (
	RegisterIntenachFieldInerreofShift = 2
	RegisterIntenachFieldInerreofMask  = 0x4
)

// GetInerreof The interrupt enable bit for the IN_ERR_EOF_CH_INT interrupt.
func (r *RegisterIntenachType) GetInerreof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenachFieldInerreofMask) != 0
}

// SetInerreof The interrupt enable bit for the IN_ERR_EOF_CH_INT interrupt.
func (r *RegisterIntenachType) SetInerreof(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenachFieldInerreofMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenachFieldInerreofMask)
	}
}

const (
	RegisterIntenachFieldOutdoneShift = 3
	RegisterIntenachFieldOutdoneMask  = 0x8
)

// GetOutdone The interrupt enable bit for the OUT_DONE_CH_INT interrupt.
func (r *RegisterIntenachType) GetOutdone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenachFieldOutdoneMask) != 0
}

// SetOutdone The interrupt enable bit for the OUT_DONE_CH_INT interrupt.
func (r *RegisterIntenachType) SetOutdone(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenachFieldOutdoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenachFieldOutdoneMask)
	}
}

const (
	RegisterIntenachFieldOuteofShift = 4
	RegisterIntenachFieldOuteofMask  = 0x10
)

// GetOuteof The interrupt enable bit for the OUT_EOF_CH_INT interrupt.
func (r *RegisterIntenachType) GetOuteof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenachFieldOuteofMask) != 0
}

// SetOuteof The interrupt enable bit for the OUT_EOF_CH_INT interrupt.
func (r *RegisterIntenachType) SetOuteof(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenachFieldOuteofMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenachFieldOuteofMask)
	}
}

const (
	RegisterIntenachFieldIndscrerrShift = 5
	RegisterIntenachFieldIndscrerrMask  = 0x20
)

// GetIndscrerr The interrupt enable bit for the IN_DSCR_ERR_CH_INT interrupt.
func (r *RegisterIntenachType) GetIndscrerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenachFieldIndscrerrMask) != 0
}

// SetIndscrerr The interrupt enable bit for the IN_DSCR_ERR_CH_INT interrupt.
func (r *RegisterIntenachType) SetIndscrerr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenachFieldIndscrerrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenachFieldIndscrerrMask)
	}
}

const (
	RegisterIntenachFieldOutdscrerrShift = 6
	RegisterIntenachFieldOutdscrerrMask  = 0x40
)

// GetOutdscrerr The interrupt enable bit for the OUT_DSCR_ERR_CH_INT interrupt.
func (r *RegisterIntenachType) GetOutdscrerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenachFieldOutdscrerrMask) != 0
}

// SetOutdscrerr The interrupt enable bit for the OUT_DSCR_ERR_CH_INT interrupt.
func (r *RegisterIntenachType) SetOutdscrerr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenachFieldOutdscrerrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenachFieldOutdscrerrMask)
	}
}

const (
	RegisterIntenachFieldIndscremptyShift = 7
	RegisterIntenachFieldIndscremptyMask  = 0x80
)

// GetIndscrempty The interrupt enable bit for the IN_DSCR_EMPTY_CH_INT interrupt.
func (r *RegisterIntenachType) GetIndscrempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenachFieldIndscremptyMask) != 0
}

// SetIndscrempty The interrupt enable bit for the IN_DSCR_EMPTY_CH_INT interrupt.
func (r *RegisterIntenachType) SetIndscrempty(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenachFieldIndscremptyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenachFieldIndscremptyMask)
	}
}

const (
	RegisterIntenachFieldOuttotaleofShift = 8
	RegisterIntenachFieldOuttotaleofMask  = 0x100
)

// GetOuttotaleof The interrupt enable bit for the OUT_TOTAL_EOF_CH_INT interrupt.
func (r *RegisterIntenachType) GetOuttotaleof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenachFieldOuttotaleofMask) != 0
}

// SetOuttotaleof The interrupt enable bit for the OUT_TOTAL_EOF_CH_INT interrupt.
func (r *RegisterIntenachType) SetOuttotaleof(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenachFieldOuttotaleofMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenachFieldOuttotaleofMask)
	}
}

const (
	RegisterIntenachFieldInfifoovfShift = 9
	RegisterIntenachFieldInfifoovfMask  = 0x200
)

// GetInfifoovf The interrupt enable bit for the INFIFO_OVF_L1_CH_INT interrupt.
func (r *RegisterIntenachType) GetInfifoovf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenachFieldInfifoovfMask) != 0
}

// SetInfifoovf The interrupt enable bit for the INFIFO_OVF_L1_CH_INT interrupt.
func (r *RegisterIntenachType) SetInfifoovf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenachFieldInfifoovfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenachFieldInfifoovfMask)
	}
}

const (
	RegisterIntenachFieldInfifoudfShift = 10
	RegisterIntenachFieldInfifoudfMask  = 0x400
)

// GetInfifoudf The interrupt enable bit for the INFIFO_UDF_L1_CH_INT interrupt.
func (r *RegisterIntenachType) GetInfifoudf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenachFieldInfifoudfMask) != 0
}

// SetInfifoudf The interrupt enable bit for the INFIFO_UDF_L1_CH_INT interrupt.
func (r *RegisterIntenachType) SetInfifoudf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenachFieldInfifoudfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenachFieldInfifoudfMask)
	}
}

const (
	RegisterIntenachFieldOutfifoovfShift = 11
	RegisterIntenachFieldOutfifoovfMask  = 0x800
)

// GetOutfifoovf The interrupt enable bit for the OUTFIFO_OVF_L1_CH_INT interrupt.
func (r *RegisterIntenachType) GetOutfifoovf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenachFieldOutfifoovfMask) != 0
}

// SetOutfifoovf The interrupt enable bit for the OUTFIFO_OVF_L1_CH_INT interrupt.
func (r *RegisterIntenachType) SetOutfifoovf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenachFieldOutfifoovfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenachFieldOutfifoovfMask)
	}
}

const (
	RegisterIntenachFieldOutfifoudfShift = 12
	RegisterIntenachFieldOutfifoudfMask  = 0x1000
)

// GetOutfifoudf The interrupt enable bit for the OUTFIFO_UDF_L1_CH_INT interrupt.
func (r *RegisterIntenachType) GetOutfifoudf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenachFieldOutfifoudfMask) != 0
}

// SetOutfifoudf The interrupt enable bit for the OUTFIFO_UDF_L1_CH_INT interrupt.
func (r *RegisterIntenachType) SetOutfifoudf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenachFieldOutfifoudfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenachFieldOutfifoudfMask)
	}
}

// RegisterIntclrchType DMA_INT_CLR_CH%s_REG.
type RegisterIntclrchType uint32

func (r *RegisterIntclrchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntclrchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntclrchType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntclrchType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIntclrchType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntclrchFieldIndoneShift = 0
	RegisterIntclrchFieldIndoneMask  = 0x1
)

// SetIndone Set this bit to clear the IN_DONE_CH_INT interrupt.
//
// SetIndone sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrchType) SetIndone() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrchFieldIndoneMask)
}

const (
	RegisterIntclrchFieldInsuceofShift = 1
	RegisterIntclrchFieldInsuceofMask  = 0x2
)

// SetInsuceof Set this bit to clear the IN_SUC_EOF_CH_INT interrupt.
//
// SetInsuceof sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrchType) SetInsuceof() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrchFieldInsuceofMask)
}

const (
	RegisterIntclrchFieldInerreofShift = 2
	RegisterIntclrchFieldInerreofMask  = 0x4
)

// SetInerreof Set this bit to clear the IN_ERR_EOF_CH_INT interrupt.
//
// SetInerreof sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrchType) SetInerreof() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrchFieldInerreofMask)
}

const (
	RegisterIntclrchFieldOutdoneShift = 3
	RegisterIntclrchFieldOutdoneMask  = 0x8
)

// SetOutdone Set this bit to clear the OUT_DONE_CH_INT interrupt.
//
// SetOutdone sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrchType) SetOutdone() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrchFieldOutdoneMask)
}

const (
	RegisterIntclrchFieldOuteofShift = 4
	RegisterIntclrchFieldOuteofMask  = 0x10
)

// SetOuteof Set this bit to clear the OUT_EOF_CH_INT interrupt.
//
// SetOuteof sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrchType) SetOuteof() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrchFieldOuteofMask)
}

const (
	RegisterIntclrchFieldIndscrerrShift = 5
	RegisterIntclrchFieldIndscrerrMask  = 0x20
)

// SetIndscrerr Set this bit to clear the IN_DSCR_ERR_CH_INT interrupt.
//
// SetIndscrerr sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrchType) SetIndscrerr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrchFieldIndscrerrMask)
}

const (
	RegisterIntclrchFieldOutdscrerrShift = 6
	RegisterIntclrchFieldOutdscrerrMask  = 0x40
)

// SetOutdscrerr Set this bit to clear the OUT_DSCR_ERR_CH_INT interrupt.
//
// SetOutdscrerr sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrchType) SetOutdscrerr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrchFieldOutdscrerrMask)
}

const (
	RegisterIntclrchFieldIndscremptyShift = 7
	RegisterIntclrchFieldIndscremptyMask  = 0x80
)

// SetIndscrempty Set this bit to clear the IN_DSCR_EMPTY_CH_INT interrupt.
//
// SetIndscrempty sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrchType) SetIndscrempty() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrchFieldIndscremptyMask)
}

const (
	RegisterIntclrchFieldOuttotaleofShift = 8
	RegisterIntclrchFieldOuttotaleofMask  = 0x100
)

// SetOuttotaleof Set this bit to clear the OUT_TOTAL_EOF_CH_INT interrupt.
//
// SetOuttotaleof sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrchType) SetOuttotaleof() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrchFieldOuttotaleofMask)
}

const (
	RegisterIntclrchFieldInfifoovfShift = 9
	RegisterIntclrchFieldInfifoovfMask  = 0x200
)

// SetInfifoovf Set this bit to clear the INFIFO_OVF_L1_CH_INT interrupt.
//
// SetInfifoovf sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrchType) SetInfifoovf() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrchFieldInfifoovfMask)
}

const (
	RegisterIntclrchFieldInfifoudfShift = 10
	RegisterIntclrchFieldInfifoudfMask  = 0x400
)

// SetInfifoudf Set this bit to clear the INFIFO_UDF_L1_CH_INT interrupt.
//
// SetInfifoudf sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrchType) SetInfifoudf() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrchFieldInfifoudfMask)
}

const (
	RegisterIntclrchFieldOutfifoovfShift = 11
	RegisterIntclrchFieldOutfifoovfMask  = 0x800
)

// SetOutfifoovf Set this bit to clear the OUTFIFO_OVF_L1_CH_INT interrupt.
//
// SetOutfifoovf sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrchType) SetOutfifoovf() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrchFieldOutfifoovfMask)
}

const (
	RegisterIntclrchFieldOutfifoudfShift = 12
	RegisterIntclrchFieldOutfifoudfMask  = 0x1000
)

// SetOutfifoudf Set this bit to clear the OUTFIFO_UDF_L1_CH_INT interrupt.
//
// SetOutfifoudf sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrchType) SetOutfifoudf() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrchFieldOutfifoudfMask)
}

// RegisterIntstch1Type DMA_INT_ST_CH1_REG.
type RegisterIntstch1Type uint32

func (r *RegisterIntstch1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntstch1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntstch1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntstch1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntstch1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntstch1FieldIndoneShift = 0
	RegisterIntstch1FieldIndoneMask  = 0x1
)

// GetIndone The raw interrupt status bit for the IN_DONE_CH_INT interrupt.
func (r *RegisterIntstch1Type) GetIndone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstch1FieldIndoneMask) != 0
}

const (
	RegisterIntstch1FieldInsuceofShift = 1
	RegisterIntstch1FieldInsuceofMask  = 0x2
)

// GetInsuceof The raw interrupt status bit for the IN_SUC_EOF_CH_INT interrupt.
func (r *RegisterIntstch1Type) GetInsuceof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstch1FieldInsuceofMask) != 0
}

const (
	RegisterIntstch1FieldInerreofShift = 2
	RegisterIntstch1FieldInerreofMask  = 0x4
)

// GetInerreof The raw interrupt status bit for the IN_ERR_EOF_CH_INT interrupt.
func (r *RegisterIntstch1Type) GetInerreof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstch1FieldInerreofMask) != 0
}

const (
	RegisterIntstch1FieldOutdoneShift = 3
	RegisterIntstch1FieldOutdoneMask  = 0x8
)

// GetOutdone The raw interrupt status bit for the OUT_DONE_CH_INT interrupt.
func (r *RegisterIntstch1Type) GetOutdone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstch1FieldOutdoneMask) != 0
}

const (
	RegisterIntstch1FieldOuteofShift = 4
	RegisterIntstch1FieldOuteofMask  = 0x10
)

// GetOuteof The raw interrupt status bit for the OUT_EOF_CH_INT interrupt.
func (r *RegisterIntstch1Type) GetOuteof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstch1FieldOuteofMask) != 0
}

const (
	RegisterIntstch1FieldIndscrerrShift = 5
	RegisterIntstch1FieldIndscrerrMask  = 0x20
)

// GetIndscrerr The raw interrupt status bit for the IN_DSCR_ERR_CH_INT interrupt.
func (r *RegisterIntstch1Type) GetIndscrerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstch1FieldIndscrerrMask) != 0
}

const (
	RegisterIntstch1FieldOutdscrerrShift = 6
	RegisterIntstch1FieldOutdscrerrMask  = 0x40
)

// GetOutdscrerr The raw interrupt status bit for the OUT_DSCR_ERR_CH_INT interrupt.
func (r *RegisterIntstch1Type) GetOutdscrerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstch1FieldOutdscrerrMask) != 0
}

const (
	RegisterIntstch1FieldIndscremptyShift = 7
	RegisterIntstch1FieldIndscremptyMask  = 0x80
)

// GetIndscrempty The raw interrupt status bit for the IN_DSCR_EMPTY_CH_INT interrupt.
func (r *RegisterIntstch1Type) GetIndscrempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstch1FieldIndscremptyMask) != 0
}

const (
	RegisterIntstch1FieldOuttotaleofShift = 8
	RegisterIntstch1FieldOuttotaleofMask  = 0x100
)

// GetOuttotaleof The raw interrupt status bit for the OUT_TOTAL_EOF_CH_INT interrupt.
func (r *RegisterIntstch1Type) GetOuttotaleof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstch1FieldOuttotaleofMask) != 0
}

const (
	RegisterIntstch1FieldInfifoovfShift = 9
	RegisterIntstch1FieldInfifoovfMask  = 0x200
)

// GetInfifoovf The raw interrupt status bit for the INFIFO_OVF_L1_CH_INT interrupt.
func (r *RegisterIntstch1Type) GetInfifoovf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstch1FieldInfifoovfMask) != 0
}

const (
	RegisterIntstch1FieldInfifoudfShift = 10
	RegisterIntstch1FieldInfifoudfMask  = 0x400
)

// GetInfifoudf The raw interrupt status bit for the INFIFO_UDF_L1_CH_INT interrupt.
func (r *RegisterIntstch1Type) GetInfifoudf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstch1FieldInfifoudfMask) != 0
}

const (
	RegisterIntstch1FieldOutfifoovfShift = 11
	RegisterIntstch1FieldOutfifoovfMask  = 0x800
)

// GetOutfifoovf The raw interrupt status bit for the OUTFIFO_OVF_L1_CH_INT interrupt.
func (r *RegisterIntstch1Type) GetOutfifoovf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstch1FieldOutfifoovfMask) != 0
}

const (
	RegisterIntstch1FieldOutfifoudfShift = 12
	RegisterIntstch1FieldOutfifoudfMask  = 0x1000
)

// GetOutfifoudf The raw interrupt status bit for the OUTFIFO_UDF_L1_CH_INT interrupt.
func (r *RegisterIntstch1Type) GetOutfifoudf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstch1FieldOutfifoudfMask) != 0
}

// RegisterIntstch2Type DMA_INT_ST_CH2_REG.
type RegisterIntstch2Type uint32

func (r *RegisterIntstch2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntstch2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntstch2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntstch2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntstch2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntstch2FieldIndoneShift = 0
	RegisterIntstch2FieldIndoneMask  = 0x1
)

// GetIndone The raw interrupt status bit for the IN_DONE_CH_INT interrupt.
func (r *RegisterIntstch2Type) GetIndone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstch2FieldIndoneMask) != 0
}

const (
	RegisterIntstch2FieldInsuceofShift = 1
	RegisterIntstch2FieldInsuceofMask  = 0x2
)

// GetInsuceof The raw interrupt status bit for the IN_SUC_EOF_CH_INT interrupt.
func (r *RegisterIntstch2Type) GetInsuceof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstch2FieldInsuceofMask) != 0
}

const (
	RegisterIntstch2FieldInerreofShift = 2
	RegisterIntstch2FieldInerreofMask  = 0x4
)

// GetInerreof The raw interrupt status bit for the IN_ERR_EOF_CH_INT interrupt.
func (r *RegisterIntstch2Type) GetInerreof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstch2FieldInerreofMask) != 0
}

const (
	RegisterIntstch2FieldOutdoneShift = 3
	RegisterIntstch2FieldOutdoneMask  = 0x8
)

// GetOutdone The raw interrupt status bit for the OUT_DONE_CH_INT interrupt.
func (r *RegisterIntstch2Type) GetOutdone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstch2FieldOutdoneMask) != 0
}

const (
	RegisterIntstch2FieldOuteofShift = 4
	RegisterIntstch2FieldOuteofMask  = 0x10
)

// GetOuteof The raw interrupt status bit for the OUT_EOF_CH_INT interrupt.
func (r *RegisterIntstch2Type) GetOuteof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstch2FieldOuteofMask) != 0
}

const (
	RegisterIntstch2FieldIndscrerrShift = 5
	RegisterIntstch2FieldIndscrerrMask  = 0x20
)

// GetIndscrerr The raw interrupt status bit for the IN_DSCR_ERR_CH_INT interrupt.
func (r *RegisterIntstch2Type) GetIndscrerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstch2FieldIndscrerrMask) != 0
}

const (
	RegisterIntstch2FieldOutdscrerrShift = 6
	RegisterIntstch2FieldOutdscrerrMask  = 0x40
)

// GetOutdscrerr The raw interrupt status bit for the OUT_DSCR_ERR_CH_INT interrupt.
func (r *RegisterIntstch2Type) GetOutdscrerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstch2FieldOutdscrerrMask) != 0
}

const (
	RegisterIntstch2FieldIndscremptyShift = 7
	RegisterIntstch2FieldIndscremptyMask  = 0x80
)

// GetIndscrempty The raw interrupt status bit for the IN_DSCR_EMPTY_CH_INT interrupt.
func (r *RegisterIntstch2Type) GetIndscrempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstch2FieldIndscremptyMask) != 0
}

const (
	RegisterIntstch2FieldOuttotaleofShift = 8
	RegisterIntstch2FieldOuttotaleofMask  = 0x100
)

// GetOuttotaleof The raw interrupt status bit for the OUT_TOTAL_EOF_CH_INT interrupt.
func (r *RegisterIntstch2Type) GetOuttotaleof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstch2FieldOuttotaleofMask) != 0
}

const (
	RegisterIntstch2FieldInfifoovfShift = 9
	RegisterIntstch2FieldInfifoovfMask  = 0x200
)

// GetInfifoovf The raw interrupt status bit for the INFIFO_OVF_L1_CH_INT interrupt.
func (r *RegisterIntstch2Type) GetInfifoovf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstch2FieldInfifoovfMask) != 0
}

const (
	RegisterIntstch2FieldInfifoudfShift = 10
	RegisterIntstch2FieldInfifoudfMask  = 0x400
)

// GetInfifoudf The raw interrupt status bit for the INFIFO_UDF_L1_CH_INT interrupt.
func (r *RegisterIntstch2Type) GetInfifoudf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstch2FieldInfifoudfMask) != 0
}

const (
	RegisterIntstch2FieldOutfifoovfShift = 11
	RegisterIntstch2FieldOutfifoovfMask  = 0x800
)

// GetOutfifoovf The raw interrupt status bit for the OUTFIFO_OVF_L1_CH_INT interrupt.
func (r *RegisterIntstch2Type) GetOutfifoovf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstch2FieldOutfifoovfMask) != 0
}

const (
	RegisterIntstch2FieldOutfifoudfShift = 12
	RegisterIntstch2FieldOutfifoudfMask  = 0x1000
)

// GetOutfifoudf The raw interrupt status bit for the OUTFIFO_UDF_L1_CH_INT interrupt.
func (r *RegisterIntstch2Type) GetOutfifoudf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstch2FieldOutfifoudfMask) != 0
}

// RegisterAhbtestType DMA_AHB_TEST_REG.
type RegisterAhbtestType uint32

func (r *RegisterAhbtestType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhbtestType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhbtestType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhbtestType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhbtestType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhbtestFieldAhbtestmodeShift = 0
	RegisterAhbtestFieldAhbtestmodeMask  = 0x7
)

// GetAhbtestmode reserved
func (r *RegisterAhbtestType) GetAhbtestmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhbtestFieldAhbtestmodeMask) >> RegisterAhbtestFieldAhbtestmodeShift)
}

// SetAhbtestmode reserved
func (r *RegisterAhbtestType) SetAhbtestmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhbtestFieldAhbtestmodeMask)|(uint32(value)<<RegisterAhbtestFieldAhbtestmodeShift))
}

const (
	RegisterAhbtestFieldAhbtestaddrShift = 4
	RegisterAhbtestFieldAhbtestaddrMask  = 0x30
)

// GetAhbtestaddr reserved
func (r *RegisterAhbtestType) GetAhbtestaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhbtestFieldAhbtestaddrMask) >> RegisterAhbtestFieldAhbtestaddrShift)
}

// SetAhbtestaddr reserved
func (r *RegisterAhbtestType) SetAhbtestaddr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhbtestFieldAhbtestaddrMask)|(uint32(value)<<RegisterAhbtestFieldAhbtestaddrShift))
}

// RegisterMiscconfType DMA_MISC_CONF_REG.
type RegisterMiscconfType uint32

func (r *RegisterMiscconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMiscconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMiscconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMiscconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMiscconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMiscconfFieldAhbmrstinterShift = 0
	RegisterMiscconfFieldAhbmrstinterMask  = 0x1
)

// GetAhbmrstinter Set this bit, then clear this bit to reset the internal ahb FSM.
func (r *RegisterMiscconfType) GetAhbmrstinter() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscconfFieldAhbmrstinterMask) != 0
}

// SetAhbmrstinter Set this bit, then clear this bit to reset the internal ahb FSM.
func (r *RegisterMiscconfType) SetAhbmrstinter(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMiscconfFieldAhbmrstinterMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMiscconfFieldAhbmrstinterMask)
	}
}

const (
	RegisterMiscconfFieldArbpridisShift = 2
	RegisterMiscconfFieldArbpridisMask  = 0x4
)

// GetArbpridis Set this bit to disable priority arbitration function.
func (r *RegisterMiscconfType) GetArbpridis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscconfFieldArbpridisMask) != 0
}

// SetArbpridis Set this bit to disable priority arbitration function.
func (r *RegisterMiscconfType) SetArbpridis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMiscconfFieldArbpridisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMiscconfFieldArbpridisMask)
	}
}

const (
	RegisterMiscconfFieldClkenShift = 3
	RegisterMiscconfFieldClkenMask  = 0x8
)

// GetClken reg_clk_en
func (r *RegisterMiscconfType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscconfFieldClkenMask) != 0
}

// SetClken reg_clk_en
func (r *RegisterMiscconfType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMiscconfFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMiscconfFieldClkenMask)
	}
}

// RegisterDateType DMA_DATE_REG.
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
	RegisterDateFieldDateMask  = 0xffffffff
)

// GetDate register version.
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate register version.
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}

// RegisterInconf0chType DMA_IN_CONF%s_CH%s_REG.
type RegisterInconf0chType uint32

func (r *RegisterInconf0chType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInconf0chType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInconf0chType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInconf0chType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInconf0chType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInconf0chFieldInrstShift = 0
	RegisterInconf0chFieldInrstMask  = 0x1
)

// GetInrst This bit is used to reset DMA channel 0 Rx FSM and Rx FIFO pointer.
func (r *RegisterInconf0chType) GetInrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInconf0chFieldInrstMask) != 0
}

// SetInrst This bit is used to reset DMA channel 0 Rx FSM and Rx FIFO pointer.
func (r *RegisterInconf0chType) SetInrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInconf0chFieldInrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInconf0chFieldInrstMask)
	}
}

const (
	RegisterInconf0chFieldInlooptestShift = 1
	RegisterInconf0chFieldInlooptestMask  = 0x2
)

// GetInlooptest reserved
func (r *RegisterInconf0chType) GetInlooptest() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInconf0chFieldInlooptestMask) != 0
}

// SetInlooptest reserved
func (r *RegisterInconf0chType) SetInlooptest(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInconf0chFieldInlooptestMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInconf0chFieldInlooptestMask)
	}
}

const (
	RegisterInconf0chFieldIndscrburstenShift = 2
	RegisterInconf0chFieldIndscrburstenMask  = 0x4
)

// GetIndscrbursten Set this bit to 1 to enable INCR burst transfer for Rx channel 0 reading link descriptor when accessing internal SRAM.
func (r *RegisterInconf0chType) GetIndscrbursten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInconf0chFieldIndscrburstenMask) != 0
}

// SetIndscrbursten Set this bit to 1 to enable INCR burst transfer for Rx channel 0 reading link descriptor when accessing internal SRAM.
func (r *RegisterInconf0chType) SetIndscrbursten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInconf0chFieldIndscrburstenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInconf0chFieldIndscrburstenMask)
	}
}

const (
	RegisterInconf0chFieldIndataburstenShift = 3
	RegisterInconf0chFieldIndataburstenMask  = 0x8
)

// GetIndatabursten Set this bit to 1 to enable INCR burst transfer for Rx channel 0 receiving data when accessing internal SRAM.
func (r *RegisterInconf0chType) GetIndatabursten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInconf0chFieldIndataburstenMask) != 0
}

// SetIndatabursten Set this bit to 1 to enable INCR burst transfer for Rx channel 0 receiving data when accessing internal SRAM.
func (r *RegisterInconf0chType) SetIndatabursten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInconf0chFieldIndataburstenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInconf0chFieldIndataburstenMask)
	}
}

const (
	RegisterInconf0chFieldMemtransenShift = 4
	RegisterInconf0chFieldMemtransenMask  = 0x10
)

// GetMemtransen Set this bit 1 to enable automatic transmitting data from memory to memory via DMA.
func (r *RegisterInconf0chType) GetMemtransen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInconf0chFieldMemtransenMask) != 0
}

// SetMemtransen Set this bit 1 to enable automatic transmitting data from memory to memory via DMA.
func (r *RegisterInconf0chType) SetMemtransen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInconf0chFieldMemtransenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInconf0chFieldMemtransenMask)
	}
}

// RegisterInconf1ch0Type DMA_IN_CONF1_CH0_REG.
type RegisterInconf1ch0Type uint32

func (r *RegisterInconf1ch0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInconf1ch0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInconf1ch0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInconf1ch0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInconf1ch0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInconf1ch0FieldIncheckownerShift = 12
	RegisterInconf1ch0FieldIncheckownerMask  = 0x1000
)

// GetIncheckowner Set this bit to enable checking the owner attribute of the link descriptor.
func (r *RegisterInconf1ch0Type) GetIncheckowner() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInconf1ch0FieldIncheckownerMask) != 0
}

// SetIncheckowner Set this bit to enable checking the owner attribute of the link descriptor.
func (r *RegisterInconf1ch0Type) SetIncheckowner(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInconf1ch0FieldIncheckownerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInconf1ch0FieldIncheckownerMask)
	}
}

// RegisterInfifostatusch0Type DMA_INFIFO_STATUS_CH0_REG.
type RegisterInfifostatusch0Type uint32

func (r *RegisterInfifostatusch0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInfifostatusch0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInfifostatusch0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInfifostatusch0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInfifostatusch0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInfifostatusch0FieldInfifofullShift = 0
	RegisterInfifostatusch0FieldInfifofullMask  = 0x1
)

// GetInfifofull L1 Rx FIFO full signal for Rx channel 0.
func (r *RegisterInfifostatusch0Type) GetInfifofull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInfifostatusch0FieldInfifofullMask) != 0
}

const (
	RegisterInfifostatusch0FieldInfifoemptyShift = 1
	RegisterInfifostatusch0FieldInfifoemptyMask  = 0x2
)

// GetInfifoempty L1 Rx FIFO empty signal for Rx channel 0.
func (r *RegisterInfifostatusch0Type) GetInfifoempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInfifostatusch0FieldInfifoemptyMask) != 0
}

const (
	RegisterInfifostatusch0FieldInfifocntShift = 2
	RegisterInfifostatusch0FieldInfifocntMask  = 0xfc
)

// GetInfifocnt The register stores the byte number of the data in L1 Rx FIFO for Rx channel 0.
func (r *RegisterInfifostatusch0Type) GetInfifocnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInfifostatusch0FieldInfifocntMask) >> RegisterInfifostatusch0FieldInfifocntShift)
}

const (
	RegisterInfifostatusch0FieldInremainunder1bShift = 23
	RegisterInfifostatusch0FieldInremainunder1bMask  = 0x800000
)

// GetInremainunder1b reserved
func (r *RegisterInfifostatusch0Type) GetInremainunder1b() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInfifostatusch0FieldInremainunder1bMask) != 0
}

const (
	RegisterInfifostatusch0FieldInremainunder2bShift = 24
	RegisterInfifostatusch0FieldInremainunder2bMask  = 0x1000000
)

// GetInremainunder2b reserved
func (r *RegisterInfifostatusch0Type) GetInremainunder2b() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInfifostatusch0FieldInremainunder2bMask) != 0
}

const (
	RegisterInfifostatusch0FieldInremainunder3bShift = 25
	RegisterInfifostatusch0FieldInremainunder3bMask  = 0x2000000
)

// GetInremainunder3b reserved
func (r *RegisterInfifostatusch0Type) GetInremainunder3b() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInfifostatusch0FieldInremainunder3bMask) != 0
}

const (
	RegisterInfifostatusch0FieldInremainunder4bShift = 26
	RegisterInfifostatusch0FieldInremainunder4bMask  = 0x4000000
)

// GetInremainunder4b reserved
func (r *RegisterInfifostatusch0Type) GetInremainunder4b() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInfifostatusch0FieldInremainunder4bMask) != 0
}

const (
	RegisterInfifostatusch0FieldInbufhungryShift = 27
	RegisterInfifostatusch0FieldInbufhungryMask  = 0x8000000
)

// GetInbufhungry reserved
func (r *RegisterInfifostatusch0Type) GetInbufhungry() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInfifostatusch0FieldInbufhungryMask) != 0
}

// RegisterInpopch0Type DMA_IN_POP_CH0_REG.
type RegisterInpopch0Type uint32

func (r *RegisterInpopch0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInpopch0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterInpopch0Type) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterInpopch0Type) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterInpopch0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInpopch0FieldInfifordataShift = 0
	RegisterInpopch0FieldInfifordataMask  = 0xfff
)

// GetInfifordata This register stores the data popping from DMA FIFO.
func (r *RegisterInpopch0Type) GetInfifordata() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterInpopch0FieldInfifordataMask) >> RegisterInpopch0FieldInfifordataShift)
}

const (
	RegisterInpopch0FieldInfifopopShift = 12
	RegisterInpopch0FieldInfifopopMask  = 0x1000
)

// GetInfifopop Set this bit to pop data from DMA FIFO.
func (r *RegisterInpopch0Type) GetInfifopop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInpopch0FieldInfifopopMask) != 0
}

// SetInfifopop Set this bit to pop data from DMA FIFO.
//
// SetInfifopop sets the field, leaving the other action fields of the register as they are.
func (r *RegisterInpopch0Type) SetInfifopop() {
	volatile.StoreUint32((*uint32)(r), RegisterInpopch0FieldInfifopopMask)
}

// RegisterInlinkchType DMA_IN_LINK_CH%s_REG.
type RegisterInlinkchType uint32

func (r *RegisterInlinkchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInlinkchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterInlinkchType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1fffff)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterInlinkchType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1fffff)&^mask)
}

func (r *RegisterInlinkchType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInlinkchFieldInlinkaddrShift = 0
	RegisterInlinkchFieldInlinkaddrMask  = 0xfffff
)

// GetInlinkaddr This register stores the 20 least significant bits of the first inlink descriptor's address.
func (r *RegisterInlinkchType) GetInlinkaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInlinkchFieldInlinkaddrMask) >> RegisterInlinkchFieldInlinkaddrShift)
}

// SetInlinkaddr This register stores the 20 least significant bits of the first inlink descriptor's address.
func (r *RegisterInlinkchType) SetInlinkaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x100000)|(uint32(value)<<RegisterInlinkchFieldInlinkaddrShift))
}

const (
	RegisterInlinkchFieldInlinkautoretShift = 20
	RegisterInlinkchFieldInlinkautoretMask  = 0x100000
)

// GetInlinkautoret Set this bit to return to current inlink descriptor's address, when there are some errors in current receiving data.
func (r *RegisterInlinkchType) GetInlinkautoret() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInlinkchFieldInlinkautoretMask) != 0
}

// SetInlinkautoret Set this bit to return to current inlink descriptor's address, when there are some errors in current receiving data.
func (r *RegisterInlinkchType) SetInlinkautoret(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffff)|RegisterInlinkchFieldInlinkautoretMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffff)&^RegisterInlinkchFieldInlinkautoretMask)
	}
}

const (
	RegisterInlinkchFieldInlinkstopShift = 21
	RegisterInlinkchFieldInlinkstopMask  = 0x200000
)

// GetInlinkstop Set this bit to stop dealing with the inlink descriptors.
func (r *RegisterInlinkchType) GetInlinkstop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInlinkchFieldInlinkstopMask) != 0
}

// SetInlinkstop Set this bit to stop dealing with the inlink descriptors.
//
// SetInlinkstop sets the field, leaving the other action fields of the register as they are.
func (r *RegisterInlinkchType) SetInlinkstop() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1fffff)|RegisterInlinkchFieldInlinkstopMask)
}

const (
	RegisterInlinkchFieldInlinkstartShift = 22
	RegisterInlinkchFieldInlinkstartMask  = 0x400000
)

// GetInlinkstart Set this bit to start dealing with the inlink descriptors.
func (r *RegisterInlinkchType) GetInlinkstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInlinkchFieldInlinkstartMask) != 0
}

// SetInlinkstart Set this bit to start dealing with the inlink descriptors.
//
// SetInlinkstart sets the field, leaving the other action fields of the register as they are.
func (r *RegisterInlinkchType) SetInlinkstart() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1fffff)|RegisterInlinkchFieldInlinkstartMask)
}

const (
	RegisterInlinkchFieldInlinkrestartShift = 23
	RegisterInlinkchFieldInlinkrestartMask  = 0x800000
)

// GetInlinkrestart Set this bit to mount a new inlink descriptor.
func (r *RegisterInlinkchType) GetInlinkrestart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInlinkchFieldInlinkrestartMask) != 0
}

// SetInlinkrestart Set this bit to mount a new inlink descriptor.
//
// SetInlinkrestart sets the field, leaving the other action fields of the register as they are.
func (r *RegisterInlinkchType) SetInlinkrestart() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1fffff)|RegisterInlinkchFieldInlinkrestartMask)
}

const (
	RegisterInlinkchFieldInlinkparkShift = 24
	RegisterInlinkchFieldInlinkparkMask  = 0x1000000
)

// GetInlinkpark 1: the inlink descriptor's FSM is in idle state. 0: the inlink descriptor's FSM is working.
func (r *RegisterInlinkchType) GetInlinkpark() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInlinkchFieldInlinkparkMask) != 0
}

// RegisterInstatech0Type DMA_IN_STATE_CH0_REG.
type RegisterInstatech0Type uint32

func (r *RegisterInstatech0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInstatech0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInstatech0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInstatech0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInstatech0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInstatech0FieldInlinkdscraddrShift = 0
	RegisterInstatech0FieldInlinkdscraddrMask  = 0x3ffff
)

// GetInlinkdscraddr This register stores the current inlink descriptor's address.
func (r *RegisterInstatech0Type) GetInlinkdscraddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInstatech0FieldInlinkdscraddrMask) >> RegisterInstatech0FieldInlinkdscraddrShift)
}

const (
	RegisterInstatech0FieldIndscrstateShift = 18
	RegisterInstatech0FieldIndscrstateMask  = 0xc0000
)

// GetIndscrstate reserved
func (r *RegisterInstatech0Type) GetIndscrstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInstatech0FieldIndscrstateMask) >> RegisterInstatech0FieldIndscrstateShift)
}

const (
	RegisterInstatech0FieldInstateShift = 20
	RegisterInstatech0FieldInstateMask  = 0x700000
)

// GetInstate reserved
func (r *RegisterInstatech0Type) GetInstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInstatech0FieldInstateMask) >> RegisterInstatech0FieldInstateShift)
}

// RegisterInsuceofdesaddrch0Type DMA_IN_SUC_EOF_DES_ADDR_CH0_REG.
type RegisterInsuceofdesaddrch0Type uint32

func (r *RegisterInsuceofdesaddrch0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInsuceofdesaddrch0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInsuceofdesaddrch0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInsuceofdesaddrch0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInsuceofdesaddrch0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInsuceofdesaddrch0FieldInsuceofdesaddrShift = 0
	RegisterInsuceofdesaddrch0FieldInsuceofdesaddrMask  = 0xffffffff
)

// GetInsuceofdesaddr This register stores the address of the inlink descriptor when the EOF bit in this descriptor is 1.
func (r *RegisterInsuceofdesaddrch0Type) GetInsuceofdesaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInsuceofdesaddrch0FieldInsuceofdesaddrMask) >> RegisterInsuceofdesaddrch0FieldInsuceofdesaddrShift)
}

// RegisterInerreofdesaddrch0Type DMA_IN_ERR_EOF_DES_ADDR_CH0_REG.
type RegisterInerreofdesaddrch0Type uint32

func (r *RegisterInerreofdesaddrch0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInerreofdesaddrch0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInerreofdesaddrch0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInerreofdesaddrch0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInerreofdesaddrch0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInerreofdesaddrch0FieldInerreofdesaddrShift = 0
	RegisterInerreofdesaddrch0FieldInerreofdesaddrMask  = 0xffffffff
)

// GetInerreofdesaddr This register stores the address of the inlink descriptor when there are some errors in current receiving data. Only used when peripheral is UHCI0.
func (r *RegisterInerreofdesaddrch0Type) GetInerreofdesaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInerreofdesaddrch0FieldInerreofdesaddrMask) >> RegisterInerreofdesaddrch0FieldInerreofdesaddrShift)
}

// RegisterIndscrch0Type DMA_IN_DSCR_CH0_REG.
type RegisterIndscrch0Type uint32

func (r *RegisterIndscrch0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIndscrch0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIndscrch0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIndscrch0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIndscrch0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIndscrch0FieldInlinkdscrShift = 0
	RegisterIndscrch0FieldInlinkdscrMask  = 0xffffffff
)

// GetInlinkdscr The address of the current inlink descriptor x.
func (r *RegisterIndscrch0Type) GetInlinkdscr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIndscrch0FieldInlinkdscrMask) >> RegisterIndscrch0FieldInlinkdscrShift)
}

// RegisterIndscrbf0chType DMA_IN_DSCR_BF%s_CH%s_REG.
type RegisterIndscrbf0chType uint32

func (r *RegisterIndscrbf0chType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIndscrbf0chType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIndscrbf0chType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIndscrbf0chType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIndscrbf0chType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIndscrbf0chFieldInlinkdscrbf0Shift = 0
	RegisterIndscrbf0chFieldInlinkdscrbf0Mask  = 0xffffffff
)

// GetInlinkdscrbf0 The address of the last inlink descriptor x-1.
func (r *RegisterIndscrbf0chType) GetInlinkdscrbf0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIndscrbf0chFieldInlinkdscrbf0Mask) >> RegisterIndscrbf0chFieldInlinkdscrbf0Shift)
}

// RegisterIndscrbf1ch0Type DMA_IN_DSCR_BF1_CH0_REG.
type RegisterIndscrbf1ch0Type uint32

func (r *RegisterIndscrbf1ch0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIndscrbf1ch0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIndscrbf1ch0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIndscrbf1ch0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIndscrbf1ch0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIndscrbf1ch0FieldInlinkdscrbf1Shift = 0
	RegisterIndscrbf1ch0FieldInlinkdscrbf1Mask  = 0xffffffff
)

// GetInlinkdscrbf1 The address of the second-to-last inlink descriptor x-2.
func (r *RegisterIndscrbf1ch0Type) GetInlinkdscrbf1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIndscrbf1ch0FieldInlinkdscrbf1Mask) >> RegisterIndscrbf1ch0FieldInlinkdscrbf1Shift)
}

// RegisterInprichType DMA_IN_PRI_CH%s_REG.
type RegisterInprichType uint32

func (r *RegisterInprichType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInprichType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInprichType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInprichType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInprichType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInprichFieldRxpriShift = 0
	RegisterInprichFieldRxpriMask  = 0xf
)

// GetRxpri The priority of Rx channel 0. The larger of the value, the higher of the priority.
func (r *RegisterInprichType) GetRxpri() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInprichFieldRxpriMask) >> RegisterInprichFieldRxpriShift)
}

// SetRxpri The priority of Rx channel 0. The larger of the value, the higher of the priority.
func (r *RegisterInprichType) SetRxpri(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInprichFieldRxpriMask)|(uint32(value)<<RegisterInprichFieldRxpriShift))
}

// RegisterInperiselchType DMA_IN_PERI_SEL_CH%s_REG.
type RegisterInperiselchType uint32

func (r *RegisterInperiselchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInperiselchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInperiselchType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInperiselchType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInperiselchType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInperiselchFieldPeriinselShift = 0
	RegisterInperiselchFieldPeriinselMask  = 0x3f
)

// GetPeriinsel This register is used to select peripheral for Rx channel 0. 0:SPI2. 1: reserved. 2: UHCI0. 3: I2S0. 4: reserved. 5: reserved. 6: AES. 7: SHA. 8: ADC_DAC.
func (r *RegisterInperiselchType) GetPeriinsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInperiselchFieldPeriinselMask) >> RegisterInperiselchFieldPeriinselShift)
}

// SetPeriinsel This register is used to select peripheral for Rx channel 0. 0:SPI2. 1: reserved. 2: UHCI0. 3: I2S0. 4: reserved. 5: reserved. 6: AES. 7: SHA. 8: ADC_DAC.
func (r *RegisterInperiselchType) SetPeriinsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInperiselchFieldPeriinselMask)|(uint32(value)<<RegisterInperiselchFieldPeriinselShift))
}

// RegisterOutconf0chType DMA_OUT_CONF%s_CH%s_REG.
type RegisterOutconf0chType uint32

func (r *RegisterOutconf0chType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutconf0chType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutconf0chType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutconf0chType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutconf0chType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutconf0chFieldOutrstShift = 0
	RegisterOutconf0chFieldOutrstMask  = 0x1
)

// GetOutrst This bit is used to reset DMA channel 0 Tx FSM and Tx FIFO pointer.
func (r *RegisterOutconf0chType) GetOutrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutconf0chFieldOutrstMask) != 0
}

// SetOutrst This bit is used to reset DMA channel 0 Tx FSM and Tx FIFO pointer.
func (r *RegisterOutconf0chType) SetOutrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutconf0chFieldOutrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutconf0chFieldOutrstMask)
	}
}

const (
	RegisterOutconf0chFieldOutlooptestShift = 1
	RegisterOutconf0chFieldOutlooptestMask  = 0x2
)

// GetOutlooptest reserved
func (r *RegisterOutconf0chType) GetOutlooptest() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutconf0chFieldOutlooptestMask) != 0
}

// SetOutlooptest reserved
func (r *RegisterOutconf0chType) SetOutlooptest(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutconf0chFieldOutlooptestMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutconf0chFieldOutlooptestMask)
	}
}

const (
	RegisterOutconf0chFieldOutautowrbackShift = 2
	RegisterOutconf0chFieldOutautowrbackMask  = 0x4
)

// GetOutautowrback Set this bit to enable automatic outlink-writeback when all the data in tx buffer has been transmitted.
func (r *RegisterOutconf0chType) GetOutautowrback() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutconf0chFieldOutautowrbackMask) != 0
}

// SetOutautowrback Set this bit to enable automatic outlink-writeback when all the data in tx buffer has been transmitted.
func (r *RegisterOutconf0chType) SetOutautowrback(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutconf0chFieldOutautowrbackMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutconf0chFieldOutautowrbackMask)
	}
}

const (
	RegisterOutconf0chFieldOuteofmodeShift = 3
	RegisterOutconf0chFieldOuteofmodeMask  = 0x8
)

// GetOuteofmode EOF flag generation mode when transmitting data. 1: EOF flag for Tx channel 0 is generated when data need to transmit has been popped from FIFO in DMA
func (r *RegisterOutconf0chType) GetOuteofmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutconf0chFieldOuteofmodeMask) != 0
}

// SetOuteofmode EOF flag generation mode when transmitting data. 1: EOF flag for Tx channel 0 is generated when data need to transmit has been popped from FIFO in DMA
func (r *RegisterOutconf0chType) SetOuteofmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutconf0chFieldOuteofmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutconf0chFieldOuteofmodeMask)
	}
}

const (
	RegisterOutconf0chFieldOutdscrburstenShift = 4
	RegisterOutconf0chFieldOutdscrburstenMask  = 0x10
)

// GetOutdscrbursten Set this bit to 1 to enable INCR burst transfer for Tx channel 0 reading link descriptor when accessing internal SRAM.
func (r *RegisterOutconf0chType) GetOutdscrbursten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutconf0chFieldOutdscrburstenMask) != 0
}

// SetOutdscrbursten Set this bit to 1 to enable INCR burst transfer for Tx channel 0 reading link descriptor when accessing internal SRAM.
func (r *RegisterOutconf0chType) SetOutdscrbursten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutconf0chFieldOutdscrburstenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutconf0chFieldOutdscrburstenMask)
	}
}

const (
	RegisterOutconf0chFieldOutdataburstenShift = 5
	RegisterOutconf0chFieldOutdataburstenMask  = 0x20
)

// GetOutdatabursten Set this bit to 1 to enable INCR burst transfer for Tx channel 0 transmitting data when accessing internal SRAM.
func (r *RegisterOutconf0chType) GetOutdatabursten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutconf0chFieldOutdataburstenMask) != 0
}

// SetOutdatabursten Set this bit to 1 to enable INCR burst transfer for Tx channel 0 transmitting data when accessing internal SRAM.
func (r *RegisterOutconf0chType) SetOutdatabursten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutconf0chFieldOutdataburstenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutconf0chFieldOutdataburstenMask)
	}
}

// RegisterOutconf1chType DMA_OUT_CONF1_CH%s_REG.
type RegisterOutconf1chType uint32

func (r *RegisterOutconf1chType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutconf1chType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutconf1chType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutconf1chType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutconf1chType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutconf1chFieldOutcheckownerShift = 12
	RegisterOutconf1chFieldOutcheckownerMask  = 0x1000
)

// GetOutcheckowner Set this bit to enable checking the owner attribute of the link descriptor.
func (r *RegisterOutconf1chType) GetOutcheckowner() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutconf1chFieldOutcheckownerMask) != 0
}

// SetOutcheckowner Set this bit to enable checking the owner attribute of the link descriptor.
func (r *RegisterOutconf1chType) SetOutcheckowner(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutconf1chFieldOutcheckownerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutconf1chFieldOutcheckownerMask)
	}
}

// RegisterOutfifostatusch0Type DMA_OUTFIFO_STATUS_CH0_REG.
type RegisterOutfifostatusch0Type uint32

func (r *RegisterOutfifostatusch0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutfifostatusch0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutfifostatusch0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutfifostatusch0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutfifostatusch0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutfifostatusch0FieldOutfifofullShift = 0
	RegisterOutfifostatusch0FieldOutfifofullMask  = 0x1
)

// GetOutfifofull L1 Tx FIFO full signal for Tx channel 0.
func (r *RegisterOutfifostatusch0Type) GetOutfifofull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutfifostatusch0FieldOutfifofullMask) != 0
}

const (
	RegisterOutfifostatusch0FieldOutfifoemptyShift = 1
	RegisterOutfifostatusch0FieldOutfifoemptyMask  = 0x2
)

// GetOutfifoempty L1 Tx FIFO empty signal for Tx channel 0.
func (r *RegisterOutfifostatusch0Type) GetOutfifoempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutfifostatusch0FieldOutfifoemptyMask) != 0
}

const (
	RegisterOutfifostatusch0FieldOutfifocntShift = 2
	RegisterOutfifostatusch0FieldOutfifocntMask  = 0xfc
)

// GetOutfifocnt The register stores the byte number of the data in L1 Tx FIFO for Tx channel 0.
func (r *RegisterOutfifostatusch0Type) GetOutfifocnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutfifostatusch0FieldOutfifocntMask) >> RegisterOutfifostatusch0FieldOutfifocntShift)
}

const (
	RegisterOutfifostatusch0FieldOutremainunder1bShift = 23
	RegisterOutfifostatusch0FieldOutremainunder1bMask  = 0x800000
)

// GetOutremainunder1b reserved
func (r *RegisterOutfifostatusch0Type) GetOutremainunder1b() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutfifostatusch0FieldOutremainunder1bMask) != 0
}

const (
	RegisterOutfifostatusch0FieldOutremainunder2bShift = 24
	RegisterOutfifostatusch0FieldOutremainunder2bMask  = 0x1000000
)

// GetOutremainunder2b reserved
func (r *RegisterOutfifostatusch0Type) GetOutremainunder2b() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutfifostatusch0FieldOutremainunder2bMask) != 0
}

const (
	RegisterOutfifostatusch0FieldOutremainunder3bShift = 25
	RegisterOutfifostatusch0FieldOutremainunder3bMask  = 0x2000000
)

// GetOutremainunder3b reserved
func (r *RegisterOutfifostatusch0Type) GetOutremainunder3b() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutfifostatusch0FieldOutremainunder3bMask) != 0
}

const (
	RegisterOutfifostatusch0FieldOutremainunder4bShift = 26
	RegisterOutfifostatusch0FieldOutremainunder4bMask  = 0x4000000
)

// GetOutremainunder4b reserved
func (r *RegisterOutfifostatusch0Type) GetOutremainunder4b() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutfifostatusch0FieldOutremainunder4bMask) != 0
}

// RegisterOutpushch0Type DMA_OUT_PUSH_CH0_REG.
type RegisterOutpushch0Type uint32

func (r *RegisterOutpushch0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutpushch0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterOutpushch0Type) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1ff)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterOutpushch0Type) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1ff)&^mask)
}

func (r *RegisterOutpushch0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutpushch0FieldOutfifowdataShift = 0
	RegisterOutpushch0FieldOutfifowdataMask  = 0x1ff
)

// GetOutfifowdata This register stores the data that need to be pushed into DMA FIFO.
func (r *RegisterOutpushch0Type) GetOutfifowdata() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOutpushch0FieldOutfifowdataMask) >> RegisterOutpushch0FieldOutfifowdataShift)
}

// SetOutfifowdata This register stores the data that need to be pushed into DMA FIFO.
func (r *RegisterOutpushch0Type) SetOutfifowdata(value uint16) {
	volatile.StoreUint32((*uint32)(r), (uint32(value) << RegisterOutpushch0FieldOutfifowdataShift))
}

const (
	RegisterOutpushch0FieldOutfifopushShift = 9
	RegisterOutpushch0FieldOutfifopushMask  = 0x200
)

// GetOutfifopush Set this bit to push data into DMA FIFO.
func (r *RegisterOutpushch0Type) GetOutfifopush() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutpushch0FieldOutfifopushMask) != 0
}

// SetOutfifopush Set this bit to push data into DMA FIFO.
//
// SetOutfifopush sets the field, leaving the other action fields of the register as they are.
func (r *RegisterOutpushch0Type) SetOutfifopush() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1ff)|RegisterOutpushch0FieldOutfifopushMask)
}

// RegisterOutlinkchType DMA_OUT_LINK_CH%s_REG.
type RegisterOutlinkchType uint32

func (r *RegisterOutlinkchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutlinkchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterOutlinkchType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffff)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterOutlinkchType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffff)&^mask)
}

func (r *RegisterOutlinkchType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutlinkchFieldOutlinkaddrShift = 0
	RegisterOutlinkchFieldOutlinkaddrMask  = 0xfffff
)

// GetOutlinkaddr This register stores the 20 least significant bits of the first outlink descriptor's address.
func (r *RegisterOutlinkchType) GetOutlinkaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutlinkchFieldOutlinkaddrMask) >> RegisterOutlinkchFieldOutlinkaddrShift)
}

// SetOutlinkaddr This register stores the 20 least significant bits of the first outlink descriptor's address.
func (r *RegisterOutlinkchType) SetOutlinkaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (uint32(value) << RegisterOutlinkchFieldOutlinkaddrShift))
}

const (
	RegisterOutlinkchFieldOutlinkstopShift = 20
	RegisterOutlinkchFieldOutlinkstopMask  = 0x100000
)

// GetOutlinkstop Set this bit to stop dealing with the outlink descriptors.
func (r *RegisterOutlinkchType) GetOutlinkstop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutlinkchFieldOutlinkstopMask) != 0
}

// SetOutlinkstop Set this bit to stop dealing with the outlink descriptors.
//
// SetOutlinkstop sets the field, leaving the other action fields of the register as they are.
func (r *RegisterOutlinkchType) SetOutlinkstop() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffff)|RegisterOutlinkchFieldOutlinkstopMask)
}

const (
	RegisterOutlinkchFieldOutlinkstartShift = 21
	RegisterOutlinkchFieldOutlinkstartMask  = 0x200000
)

// GetOutlinkstart Set this bit to start dealing with the outlink descriptors.
func (r *RegisterOutlinkchType) GetOutlinkstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutlinkchFieldOutlinkstartMask) != 0
}

// SetOutlinkstart Set this bit to start dealing with the outlink descriptors.
//
// SetOutlinkstart sets the field, leaving the other action fields of the register as they are.
func (r *RegisterOutlinkchType) SetOutlinkstart() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffff)|RegisterOutlinkchFieldOutlinkstartMask)
}

const (
	RegisterOutlinkchFieldOutlinkrestartShift = 22
	RegisterOutlinkchFieldOutlinkrestartMask  = 0x400000
)

// GetOutlinkrestart Set this bit to restart a new outlink from the last address.
func (r *RegisterOutlinkchType) GetOutlinkrestart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutlinkchFieldOutlinkrestartMask) != 0
}

// SetOutlinkrestart Set this bit to restart a new outlink from the last address.
//
// SetOutlinkrestart sets the field, leaving the other action fields of the register as they are.
func (r *RegisterOutlinkchType) SetOutlinkrestart() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffff)|RegisterOutlinkchFieldOutlinkrestartMask)
}

const (
	RegisterOutlinkchFieldOutlinkparkShift = 23
	RegisterOutlinkchFieldOutlinkparkMask  = 0x800000
)

// GetOutlinkpark 1: the outlink descriptor's FSM is in idle state. 0: the outlink descriptor's FSM is working.
func (r *RegisterOutlinkchType) GetOutlinkpark() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutlinkchFieldOutlinkparkMask) != 0
}

// RegisterOutstatech0Type DMA_OUT_STATE_CH0_REG.
type RegisterOutstatech0Type uint32

func (r *RegisterOutstatech0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutstatech0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutstatech0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutstatech0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutstatech0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutstatech0FieldOutlinkdscraddrShift = 0
	RegisterOutstatech0FieldOutlinkdscraddrMask  = 0x3ffff
)

// GetOutlinkdscraddr This register stores the current outlink descriptor's address.
func (r *RegisterOutstatech0Type) GetOutlinkdscraddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutstatech0FieldOutlinkdscraddrMask) >> RegisterOutstatech0FieldOutlinkdscraddrShift)
}

const (
	RegisterOutstatech0FieldOutdscrstateShift = 18
	RegisterOutstatech0FieldOutdscrstateMask  = 0xc0000
)

// GetOutdscrstate reserved
func (r *RegisterOutstatech0Type) GetOutdscrstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutstatech0FieldOutdscrstateMask) >> RegisterOutstatech0FieldOutdscrstateShift)
}

const (
	RegisterOutstatech0FieldOutstateShift = 20
	RegisterOutstatech0FieldOutstateMask  = 0x700000
)

// GetOutstate reserved
func (r *RegisterOutstatech0Type) GetOutstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutstatech0FieldOutstateMask) >> RegisterOutstatech0FieldOutstateShift)
}

// RegisterOuteofdesaddrchType DMA_OUT_EOF_DES_ADDR_CH%s_REG.
type RegisterOuteofdesaddrchType uint32

func (r *RegisterOuteofdesaddrchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOuteofdesaddrchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOuteofdesaddrchType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOuteofdesaddrchType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOuteofdesaddrchType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOuteofdesaddrchFieldOuteofdesaddrShift = 0
	RegisterOuteofdesaddrchFieldOuteofdesaddrMask  = 0xffffffff
)

// GetOuteofdesaddr This register stores the address of the outlink descriptor when the EOF bit in this descriptor is 1.
func (r *RegisterOuteofdesaddrchType) GetOuteofdesaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOuteofdesaddrchFieldOuteofdesaddrMask) >> RegisterOuteofdesaddrchFieldOuteofdesaddrShift)
}

// RegisterOuteofbfrdesaddrch0Type DMA_OUT_EOF_BFR_DES_ADDR_CH0_REG.
type RegisterOuteofbfrdesaddrch0Type uint32

func (r *RegisterOuteofbfrdesaddrch0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOuteofbfrdesaddrch0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOuteofbfrdesaddrch0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOuteofbfrdesaddrch0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOuteofbfrdesaddrch0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOuteofbfrdesaddrch0FieldOuteofbfrdesaddrShift = 0
	RegisterOuteofbfrdesaddrch0FieldOuteofbfrdesaddrMask  = 0xffffffff
)

// GetOuteofbfrdesaddr This register stores the address of the outlink descriptor before the last outlink descriptor.
func (r *RegisterOuteofbfrdesaddrch0Type) GetOuteofbfrdesaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOuteofbfrdesaddrch0FieldOuteofbfrdesaddrMask) >> RegisterOuteofbfrdesaddrch0FieldOuteofbfrdesaddrShift)
}

// RegisterOutdscrch0Type DMA_OUT_DSCR_CH0_REG.
type RegisterOutdscrch0Type uint32

func (r *RegisterOutdscrch0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutdscrch0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutdscrch0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutdscrch0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutdscrch0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutdscrch0FieldOutlinkdscrShift = 0
	RegisterOutdscrch0FieldOutlinkdscrMask  = 0xffffffff
)

// GetOutlinkdscr The address of the current outlink descriptor y.
func (r *RegisterOutdscrch0Type) GetOutlinkdscr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutdscrch0FieldOutlinkdscrMask) >> RegisterOutdscrch0FieldOutlinkdscrShift)
}

// RegisterOutdscrbf0ch0Type DMA_OUT_DSCR_BF0_CH0_REG.
type RegisterOutdscrbf0ch0Type uint32

func (r *RegisterOutdscrbf0ch0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutdscrbf0ch0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutdscrbf0ch0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutdscrbf0ch0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutdscrbf0ch0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutdscrbf0ch0FieldOutlinkdscrbf0Shift = 0
	RegisterOutdscrbf0ch0FieldOutlinkdscrbf0Mask  = 0xffffffff
)

// GetOutlinkdscrbf0 The address of the last outlink descriptor y-1.
func (r *RegisterOutdscrbf0ch0Type) GetOutlinkdscrbf0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutdscrbf0ch0FieldOutlinkdscrbf0Mask) >> RegisterOutdscrbf0ch0FieldOutlinkdscrbf0Shift)
}

// RegisterOutdscrbf1ch0Type DMA_OUT_DSCR_BF1_CH0_REG.
type RegisterOutdscrbf1ch0Type uint32

func (r *RegisterOutdscrbf1ch0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutdscrbf1ch0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutdscrbf1ch0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutdscrbf1ch0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutdscrbf1ch0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutdscrbf1ch0FieldOutlinkdscrbf1Shift = 0
	RegisterOutdscrbf1ch0FieldOutlinkdscrbf1Mask  = 0xffffffff
)

// GetOutlinkdscrbf1 The address of the second-to-last inlink descriptor x-2.
func (r *RegisterOutdscrbf1ch0Type) GetOutlinkdscrbf1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutdscrbf1ch0FieldOutlinkdscrbf1Mask) >> RegisterOutdscrbf1ch0FieldOutlinkdscrbf1Shift)
}

// RegisterOutprichType DMA_OUT_PRI_CH%s_REG.
type RegisterOutprichType uint32

func (r *RegisterOutprichType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutprichType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutprichType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutprichType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutprichType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutprichFieldTxpriShift = 0
	RegisterOutprichFieldTxpriMask  = 0xf
)

// GetTxpri The priority of Tx channel 0. The larger of the value, the higher of the priority.
func (r *RegisterOutprichType) GetTxpri() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutprichFieldTxpriMask) >> RegisterOutprichFieldTxpriShift)
}

// SetTxpri The priority of Tx channel 0. The larger of the value, the higher of the priority.
func (r *RegisterOutprichType) SetTxpri(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutprichFieldTxpriMask)|(uint32(value)<<RegisterOutprichFieldTxpriShift))
}

// RegisterOutperiselchType DMA_OUT_PERI_SEL_CH%s_REG.
type RegisterOutperiselchType uint32

func (r *RegisterOutperiselchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutperiselchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutperiselchType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutperiselchType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutperiselchType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutperiselchFieldPerioutselShift = 0
	RegisterOutperiselchFieldPerioutselMask  = 0x3f
)

// GetPerioutsel This register is used to select peripheral for Tx channel 0. 0:SPI2. 1: reserved. 2: UHCI0. 3: I2S0. 4: reserved. 5: reserved. 6: AES. 7: SHA. 8: ADC_DAC.
func (r *RegisterOutperiselchType) GetPerioutsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutperiselchFieldPerioutselMask) >> RegisterOutperiselchFieldPerioutselShift)
}

// SetPerioutsel This register is used to select peripheral for Tx channel 0. 0:SPI2. 1: reserved. 2: UHCI0. 3: I2S0. 4: reserved. 5: reserved. 6: AES. 7: SHA. 8: ADC_DAC.
func (r *RegisterOutperiselchType) SetPerioutsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutperiselchFieldPerioutselMask)|(uint32(value)<<RegisterOutperiselchFieldPerioutselShift))
}

// RegisterInconf1ch1Type DMA_IN_CONF1_CH1_REG.
type RegisterInconf1ch1Type uint32

func (r *RegisterInconf1ch1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInconf1ch1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInconf1ch1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInconf1ch1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInconf1ch1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInconf1ch1FieldIncheckownerShift = 12
	RegisterInconf1ch1FieldIncheckownerMask  = 0x1000
)

// GetIncheckowner Set this bit to enable checking the owner attribute of the link descriptor.
func (r *RegisterInconf1ch1Type) GetIncheckowner() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInconf1ch1FieldIncheckownerMask) != 0
}

// SetIncheckowner Set this bit to enable checking the owner attribute of the link descriptor.
func (r *RegisterInconf1ch1Type) SetIncheckowner(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInconf1ch1FieldIncheckownerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInconf1ch1FieldIncheckownerMask)
	}
}

// RegisterInfifostatusch1Type DMA_INFIFO_STATUS_CH1_REG.
type RegisterInfifostatusch1Type uint32

func (r *RegisterInfifostatusch1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInfifostatusch1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInfifostatusch1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInfifostatusch1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInfifostatusch1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInfifostatusch1FieldInfifofullShift = 0
	RegisterInfifostatusch1FieldInfifofullMask  = 0x1
)

// GetInfifofull L1 Rx FIFO full signal for Rx channel 1.
func (r *RegisterInfifostatusch1Type) GetInfifofull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInfifostatusch1FieldInfifofullMask) != 0
}

const (
	RegisterInfifostatusch1FieldInfifoemptyShift = 1
	RegisterInfifostatusch1FieldInfifoemptyMask  = 0x2
)

// GetInfifoempty L1 Rx FIFO empty signal for Rx channel 1.
func (r *RegisterInfifostatusch1Type) GetInfifoempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInfifostatusch1FieldInfifoemptyMask) != 0
}

const (
	RegisterInfifostatusch1FieldInfifocntShift = 2
	RegisterInfifostatusch1FieldInfifocntMask  = 0xfc
)

// GetInfifocnt The register stores the byte number of the data in L1 Rx FIFO for Rx channel 1.
func (r *RegisterInfifostatusch1Type) GetInfifocnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInfifostatusch1FieldInfifocntMask) >> RegisterInfifostatusch1FieldInfifocntShift)
}

const (
	RegisterInfifostatusch1FieldInremainunder1bShift = 23
	RegisterInfifostatusch1FieldInremainunder1bMask  = 0x800000
)

// GetInremainunder1b reserved
func (r *RegisterInfifostatusch1Type) GetInremainunder1b() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInfifostatusch1FieldInremainunder1bMask) != 0
}

const (
	RegisterInfifostatusch1FieldInremainunder2bShift = 24
	RegisterInfifostatusch1FieldInremainunder2bMask  = 0x1000000
)

// GetInremainunder2b reserved
func (r *RegisterInfifostatusch1Type) GetInremainunder2b() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInfifostatusch1FieldInremainunder2bMask) != 0
}

const (
	RegisterInfifostatusch1FieldInremainunder3bShift = 25
	RegisterInfifostatusch1FieldInremainunder3bMask  = 0x2000000
)

// GetInremainunder3b reserved
func (r *RegisterInfifostatusch1Type) GetInremainunder3b() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInfifostatusch1FieldInremainunder3bMask) != 0
}

const (
	RegisterInfifostatusch1FieldInremainunder4bShift = 26
	RegisterInfifostatusch1FieldInremainunder4bMask  = 0x4000000
)

// GetInremainunder4b reserved
func (r *RegisterInfifostatusch1Type) GetInremainunder4b() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInfifostatusch1FieldInremainunder4bMask) != 0
}

const (
	RegisterInfifostatusch1FieldInbufhungryShift = 27
	RegisterInfifostatusch1FieldInbufhungryMask  = 0x8000000
)

// GetInbufhungry reserved
func (r *RegisterInfifostatusch1Type) GetInbufhungry() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInfifostatusch1FieldInbufhungryMask) != 0
}

// RegisterInpopch1Type DMA_IN_POP_CH1_REG.
type RegisterInpopch1Type uint32

func (r *RegisterInpopch1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInpopch1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterInpopch1Type) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterInpopch1Type) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterInpopch1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInpopch1FieldInfifordataShift = 0
	RegisterInpopch1FieldInfifordataMask  = 0xfff
)

// GetInfifordata This register stores the data popping from DMA FIFO.
func (r *RegisterInpopch1Type) GetInfifordata() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterInpopch1FieldInfifordataMask) >> RegisterInpopch1FieldInfifordataShift)
}

const (
	RegisterInpopch1FieldInfifopopShift = 12
	RegisterInpopch1FieldInfifopopMask  = 0x1000
)

// GetInfifopop Set this bit to pop data from DMA FIFO.
func (r *RegisterInpopch1Type) GetInfifopop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInpopch1FieldInfifopopMask) != 0
}

// SetInfifopop Set this bit to pop data from DMA FIFO.
//
// SetInfifopop sets the field, leaving the other action fields of the register as they are.
func (r *RegisterInpopch1Type) SetInfifopop() {
	volatile.StoreUint32((*uint32)(r), RegisterInpopch1FieldInfifopopMask)
}

// RegisterInstatech1Type DMA_IN_STATE_CH1_REG.
type RegisterInstatech1Type uint32

func (r *RegisterInstatech1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInstatech1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInstatech1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInstatech1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInstatech1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInstatech1FieldInlinkdscraddrShift = 0
	RegisterInstatech1FieldInlinkdscraddrMask  = 0x3ffff
)

// GetInlinkdscraddr This register stores the current inlink descriptor's address.
func (r *RegisterInstatech1Type) GetInlinkdscraddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInstatech1FieldInlinkdscraddrMask) >> RegisterInstatech1FieldInlinkdscraddrShift)
}

const (
	RegisterInstatech1FieldIndscrstateShift = 18
	RegisterInstatech1FieldIndscrstateMask  = 0xc0000
)

// GetIndscrstate reserved
func (r *RegisterInstatech1Type) GetIndscrstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInstatech1FieldIndscrstateMask) >> RegisterInstatech1FieldIndscrstateShift)
}

const (
	RegisterInstatech1FieldInstateShift = 20
	RegisterInstatech1FieldInstateMask  = 0x700000
)

// GetInstate reserved
func (r *RegisterInstatech1Type) GetInstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInstatech1FieldInstateMask) >> RegisterInstatech1FieldInstateShift)
}

// RegisterInsuceofdesaddrch1Type DMA_IN_SUC_EOF_DES_ADDR_CH1_REG.
type RegisterInsuceofdesaddrch1Type uint32

func (r *RegisterInsuceofdesaddrch1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInsuceofdesaddrch1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInsuceofdesaddrch1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInsuceofdesaddrch1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInsuceofdesaddrch1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInsuceofdesaddrch1FieldInsuceofdesaddrShift = 0
	RegisterInsuceofdesaddrch1FieldInsuceofdesaddrMask  = 0xffffffff
)

// GetInsuceofdesaddr This register stores the address of the inlink descriptor when the EOF bit in this descriptor is 1.
func (r *RegisterInsuceofdesaddrch1Type) GetInsuceofdesaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInsuceofdesaddrch1FieldInsuceofdesaddrMask) >> RegisterInsuceofdesaddrch1FieldInsuceofdesaddrShift)
}

// RegisterInerreofdesaddrch1Type DMA_IN_ERR_EOF_DES_ADDR_CH1_REG.
type RegisterInerreofdesaddrch1Type uint32

func (r *RegisterInerreofdesaddrch1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInerreofdesaddrch1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInerreofdesaddrch1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInerreofdesaddrch1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInerreofdesaddrch1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInerreofdesaddrch1FieldInerreofdesaddrShift = 0
	RegisterInerreofdesaddrch1FieldInerreofdesaddrMask  = 0xffffffff
)

// GetInerreofdesaddr This register stores the address of the inlink descriptor when there are some errors in current receiving data. Only used when peripheral is UHCI0.
func (r *RegisterInerreofdesaddrch1Type) GetInerreofdesaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInerreofdesaddrch1FieldInerreofdesaddrMask) >> RegisterInerreofdesaddrch1FieldInerreofdesaddrShift)
}

// RegisterIndscrch1Type DMA_IN_DSCR_CH1_REG.
type RegisterIndscrch1Type uint32

func (r *RegisterIndscrch1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIndscrch1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIndscrch1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIndscrch1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIndscrch1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIndscrch1FieldInlinkdscrShift = 0
	RegisterIndscrch1FieldInlinkdscrMask  = 0xffffffff
)

// GetInlinkdscr The address of the current inlink descriptor x.
func (r *RegisterIndscrch1Type) GetInlinkdscr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIndscrch1FieldInlinkdscrMask) >> RegisterIndscrch1FieldInlinkdscrShift)
}

// RegisterIndscrbf1ch1Type DMA_IN_DSCR_BF1_CH1_REG.
type RegisterIndscrbf1ch1Type uint32

func (r *RegisterIndscrbf1ch1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIndscrbf1ch1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIndscrbf1ch1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIndscrbf1ch1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIndscrbf1ch1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIndscrbf1ch1FieldInlinkdscrbf1Shift = 0
	RegisterIndscrbf1ch1FieldInlinkdscrbf1Mask  = 0xffffffff
)

// GetInlinkdscrbf1 The address of the second-to-last inlink descriptor x-2.
func (r *RegisterIndscrbf1ch1Type) GetInlinkdscrbf1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIndscrbf1ch1FieldInlinkdscrbf1Mask) >> RegisterIndscrbf1ch1FieldInlinkdscrbf1Shift)
}

// RegisterOutfifostatusch1Type DMA_OUTFIFO_STATUS_CH1_REG.
type RegisterOutfifostatusch1Type uint32

func (r *RegisterOutfifostatusch1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutfifostatusch1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutfifostatusch1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutfifostatusch1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutfifostatusch1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutfifostatusch1FieldOutfifofullShift = 0
	RegisterOutfifostatusch1FieldOutfifofullMask  = 0x1
)

// GetOutfifofull L1 Tx FIFO full signal for Tx channel 1.
func (r *RegisterOutfifostatusch1Type) GetOutfifofull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutfifostatusch1FieldOutfifofullMask) != 0
}

const (
	RegisterOutfifostatusch1FieldOutfifoemptyShift = 1
	RegisterOutfifostatusch1FieldOutfifoemptyMask  = 0x2
)

// GetOutfifoempty L1 Tx FIFO empty signal for Tx channel 1.
func (r *RegisterOutfifostatusch1Type) GetOutfifoempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutfifostatusch1FieldOutfifoemptyMask) != 0
}

const (
	RegisterOutfifostatusch1FieldOutfifocntShift = 2
	RegisterOutfifostatusch1FieldOutfifocntMask  = 0xfc
)

// GetOutfifocnt The register stores the byte number of the data in L1 Tx FIFO for Tx channel 1.
func (r *RegisterOutfifostatusch1Type) GetOutfifocnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutfifostatusch1FieldOutfifocntMask) >> RegisterOutfifostatusch1FieldOutfifocntShift)
}

const (
	RegisterOutfifostatusch1FieldOutremainunder1bShift = 23
	RegisterOutfifostatusch1FieldOutremainunder1bMask  = 0x800000
)

// GetOutremainunder1b reserved
func (r *RegisterOutfifostatusch1Type) GetOutremainunder1b() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutfifostatusch1FieldOutremainunder1bMask) != 0
}

const (
	RegisterOutfifostatusch1FieldOutremainunder2bShift = 24
	RegisterOutfifostatusch1FieldOutremainunder2bMask  = 0x1000000
)

// GetOutremainunder2b reserved
func (r *RegisterOutfifostatusch1Type) GetOutremainunder2b() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutfifostatusch1FieldOutremainunder2bMask) != 0
}

const (
	RegisterOutfifostatusch1FieldOutremainunder3bShift = 25
	RegisterOutfifostatusch1FieldOutremainunder3bMask  = 0x2000000
)

// GetOutremainunder3b reserved
func (r *RegisterOutfifostatusch1Type) GetOutremainunder3b() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutfifostatusch1FieldOutremainunder3bMask) != 0
}

const (
	RegisterOutfifostatusch1FieldOutremainunder4bShift = 26
	RegisterOutfifostatusch1FieldOutremainunder4bMask  = 0x4000000
)

// GetOutremainunder4b reserved
func (r *RegisterOutfifostatusch1Type) GetOutremainunder4b() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutfifostatusch1FieldOutremainunder4bMask) != 0
}

// RegisterOutpushch1Type DMA_OUT_PUSH_CH1_REG.
type RegisterOutpushch1Type uint32

func (r *RegisterOutpushch1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutpushch1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterOutpushch1Type) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1ff)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterOutpushch1Type) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1ff)&^mask)
}

func (r *RegisterOutpushch1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutpushch1FieldOutfifowdataShift = 0
	RegisterOutpushch1FieldOutfifowdataMask  = 0x1ff
)

// GetOutfifowdata This register stores the data that need to be pushed into DMA FIFO.
func (r *RegisterOutpushch1Type) GetOutfifowdata() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOutpushch1FieldOutfifowdataMask) >> RegisterOutpushch1FieldOutfifowdataShift)
}

// SetOutfifowdata This register stores the data that need to be pushed into DMA FIFO.
func (r *RegisterOutpushch1Type) SetOutfifowdata(value uint16) {
	volatile.StoreUint32((*uint32)(r), (uint32(value) << RegisterOutpushch1FieldOutfifowdataShift))
}

const (
	RegisterOutpushch1FieldOutfifopushShift = 9
	RegisterOutpushch1FieldOutfifopushMask  = 0x200
)

// GetOutfifopush Set this bit to push data into DMA FIFO.
func (r *RegisterOutpushch1Type) GetOutfifopush() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutpushch1FieldOutfifopushMask) != 0
}

// SetOutfifopush Set this bit to push data into DMA FIFO.
//
// SetOutfifopush sets the field, leaving the other action fields of the register as they are.
func (r *RegisterOutpushch1Type) SetOutfifopush() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1ff)|RegisterOutpushch1FieldOutfifopushMask)
}

// RegisterOutstatech1Type DMA_OUT_STATE_CH1_REG.
type RegisterOutstatech1Type uint32

func (r *RegisterOutstatech1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutstatech1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutstatech1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutstatech1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutstatech1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutstatech1FieldOutlinkdscraddrShift = 0
	RegisterOutstatech1FieldOutlinkdscraddrMask  = 0x3ffff
)

// GetOutlinkdscraddr This register stores the current outlink descriptor's address.
func (r *RegisterOutstatech1Type) GetOutlinkdscraddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutstatech1FieldOutlinkdscraddrMask) >> RegisterOutstatech1FieldOutlinkdscraddrShift)
}

const (
	RegisterOutstatech1FieldOutdscrstateShift = 18
	RegisterOutstatech1FieldOutdscrstateMask  = 0xc0000
)

// GetOutdscrstate reserved
func (r *RegisterOutstatech1Type) GetOutdscrstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutstatech1FieldOutdscrstateMask) >> RegisterOutstatech1FieldOutdscrstateShift)
}

const (
	RegisterOutstatech1FieldOutstateShift = 20
	RegisterOutstatech1FieldOutstateMask  = 0x700000
)

// GetOutstate reserved
func (r *RegisterOutstatech1Type) GetOutstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutstatech1FieldOutstateMask) >> RegisterOutstatech1FieldOutstateShift)
}

// RegisterOuteofbfrdesaddrch1Type DMA_OUT_EOF_BFR_DES_ADDR_CH1_REG.
type RegisterOuteofbfrdesaddrch1Type uint32

func (r *RegisterOuteofbfrdesaddrch1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOuteofbfrdesaddrch1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOuteofbfrdesaddrch1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOuteofbfrdesaddrch1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOuteofbfrdesaddrch1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOuteofbfrdesaddrch1FieldOuteofbfrdesaddrShift = 0
	RegisterOuteofbfrdesaddrch1FieldOuteofbfrdesaddrMask  = 0xffffffff
)

// GetOuteofbfrdesaddr This register stores the address of the outlink descriptor before the last outlink descriptor.
func (r *RegisterOuteofbfrdesaddrch1Type) GetOuteofbfrdesaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOuteofbfrdesaddrch1FieldOuteofbfrdesaddrMask) >> RegisterOuteofbfrdesaddrch1FieldOuteofbfrdesaddrShift)
}

// RegisterOutdscrch1Type DMA_OUT_DSCR_CH1_REG.
type RegisterOutdscrch1Type uint32

func (r *RegisterOutdscrch1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutdscrch1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutdscrch1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutdscrch1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutdscrch1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutdscrch1FieldOutlinkdscrShift = 0
	RegisterOutdscrch1FieldOutlinkdscrMask  = 0xffffffff
)

// GetOutlinkdscr The address of the current outlink descriptor y.
func (r *RegisterOutdscrch1Type) GetOutlinkdscr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutdscrch1FieldOutlinkdscrMask) >> RegisterOutdscrch1FieldOutlinkdscrShift)
}

// RegisterOutdscrbf0ch1Type DMA_OUT_DSCR_BF0_CH1_REG.
type RegisterOutdscrbf0ch1Type uint32

func (r *RegisterOutdscrbf0ch1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutdscrbf0ch1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutdscrbf0ch1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutdscrbf0ch1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutdscrbf0ch1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutdscrbf0ch1FieldOutlinkdscrbf0Shift = 0
	RegisterOutdscrbf0ch1FieldOutlinkdscrbf0Mask  = 0xffffffff
)

// GetOutlinkdscrbf0 The address of the last outlink descriptor y-1.
func (r *RegisterOutdscrbf0ch1Type) GetOutlinkdscrbf0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutdscrbf0ch1FieldOutlinkdscrbf0Mask) >> RegisterOutdscrbf0ch1FieldOutlinkdscrbf0Shift)
}

// RegisterOutdscrbf1ch1Type DMA_OUT_DSCR_BF1_CH1_REG.
type RegisterOutdscrbf1ch1Type uint32

func (r *RegisterOutdscrbf1ch1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutdscrbf1ch1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutdscrbf1ch1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutdscrbf1ch1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutdscrbf1ch1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutdscrbf1ch1FieldOutlinkdscrbf1Shift = 0
	RegisterOutdscrbf1ch1FieldOutlinkdscrbf1Mask  = 0xffffffff
)

// GetOutlinkdscrbf1 The address of the second-to-last inlink descriptor x-2.
func (r *RegisterOutdscrbf1ch1Type) GetOutlinkdscrbf1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutdscrbf1ch1FieldOutlinkdscrbf1Mask) >> RegisterOutdscrbf1ch1FieldOutlinkdscrbf1Shift)
}

// RegisterInconf1ch2Type DMA_IN_CONF1_CH2_REG.
type RegisterInconf1ch2Type uint32

func (r *RegisterInconf1ch2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInconf1ch2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInconf1ch2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInconf1ch2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInconf1ch2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInconf1ch2FieldIncheckownerShift = 12
	RegisterInconf1ch2FieldIncheckownerMask  = 0x1000
)

// GetIncheckowner Set this bit to enable checking the owner attribute of the link descriptor.
func (r *RegisterInconf1ch2Type) GetIncheckowner() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInconf1ch2FieldIncheckownerMask) != 0
}

// SetIncheckowner Set this bit to enable checking the owner attribute of the link descriptor.
func (r *RegisterInconf1ch2Type) SetIncheckowner(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInconf1ch2FieldIncheckownerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInconf1ch2FieldIncheckownerMask)
	}
}

// RegisterInfifostatusch2Type DMA_INFIFO_STATUS_CH2_REG.
type RegisterInfifostatusch2Type uint32

func (r *RegisterInfifostatusch2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInfifostatusch2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInfifostatusch2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInfifostatusch2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInfifostatusch2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInfifostatusch2FieldInfifofullShift = 0
	RegisterInfifostatusch2FieldInfifofullMask  = 0x1
)

// GetInfifofull L1 Rx FIFO full signal for Rx channel 2.
func (r *RegisterInfifostatusch2Type) GetInfifofull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInfifostatusch2FieldInfifofullMask) != 0
}

const (
	RegisterInfifostatusch2FieldInfifoemptyShift = 1
	RegisterInfifostatusch2FieldInfifoemptyMask  = 0x2
)

// GetInfifoempty L1 Rx FIFO empty signal for Rx channel 2.
func (r *RegisterInfifostatusch2Type) GetInfifoempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInfifostatusch2FieldInfifoemptyMask) != 0
}

const (
	RegisterInfifostatusch2FieldInfifocntShift = 2
	RegisterInfifostatusch2FieldInfifocntMask  = 0xfc
)

// GetInfifocnt The register stores the byte number of the data in L1 Rx FIFO for Rx channel 2.
func (r *RegisterInfifostatusch2Type) GetInfifocnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInfifostatusch2FieldInfifocntMask) >> RegisterInfifostatusch2FieldInfifocntShift)
}

const (
	RegisterInfifostatusch2FieldInremainunder1bShift = 23
	RegisterInfifostatusch2FieldInremainunder1bMask  = 0x800000
)

// GetInremainunder1b reserved
func (r *RegisterInfifostatusch2Type) GetInremainunder1b() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInfifostatusch2FieldInremainunder1bMask) != 0
}

const (
	RegisterInfifostatusch2FieldInremainunder2bShift = 24
	RegisterInfifostatusch2FieldInremainunder2bMask  = 0x1000000
)

// GetInremainunder2b reserved
func (r *RegisterInfifostatusch2Type) GetInremainunder2b() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInfifostatusch2FieldInremainunder2bMask) != 0
}

const (
	RegisterInfifostatusch2FieldInremainunder3bShift = 25
	RegisterInfifostatusch2FieldInremainunder3bMask  = 0x2000000
)

// GetInremainunder3b reserved
func (r *RegisterInfifostatusch2Type) GetInremainunder3b() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInfifostatusch2FieldInremainunder3bMask) != 0
}

const (
	RegisterInfifostatusch2FieldInremainunder4bShift = 26
	RegisterInfifostatusch2FieldInremainunder4bMask  = 0x4000000
)

// GetInremainunder4b reserved
func (r *RegisterInfifostatusch2Type) GetInremainunder4b() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInfifostatusch2FieldInremainunder4bMask) != 0
}

const (
	RegisterInfifostatusch2FieldInbufhungryShift = 27
	RegisterInfifostatusch2FieldInbufhungryMask  = 0x8000000
)

// GetInbufhungry reserved
func (r *RegisterInfifostatusch2Type) GetInbufhungry() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInfifostatusch2FieldInbufhungryMask) != 0
}

// RegisterInpopch2Type DMA_IN_POP_CH2_REG.
type RegisterInpopch2Type uint32

func (r *RegisterInpopch2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInpopch2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterInpopch2Type) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterInpopch2Type) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterInpopch2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInpopch2FieldInfifordataShift = 0
	RegisterInpopch2FieldInfifordataMask  = 0xfff
)

// GetInfifordata This register stores the data popping from DMA FIFO.
func (r *RegisterInpopch2Type) GetInfifordata() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterInpopch2FieldInfifordataMask) >> RegisterInpopch2FieldInfifordataShift)
}

const (
	RegisterInpopch2FieldInfifopopShift = 12
	RegisterInpopch2FieldInfifopopMask  = 0x1000
)

// GetInfifopop Set this bit to pop data from DMA FIFO.
func (r *RegisterInpopch2Type) GetInfifopop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInpopch2FieldInfifopopMask) != 0
}

// SetInfifopop Set this bit to pop data from DMA FIFO.
//
// SetInfifopop sets the field, leaving the other action fields of the register as they are.
func (r *RegisterInpopch2Type) SetInfifopop() {
	volatile.StoreUint32((*uint32)(r), RegisterInpopch2FieldInfifopopMask)
}

// RegisterInstatech2Type DMA_IN_STATE_CH2_REG.
type RegisterInstatech2Type uint32

func (r *RegisterInstatech2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInstatech2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInstatech2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInstatech2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInstatech2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInstatech2FieldInlinkdscraddrShift = 0
	RegisterInstatech2FieldInlinkdscraddrMask  = 0x3ffff
)

// GetInlinkdscraddr This register stores the current inlink descriptor's address.
func (r *RegisterInstatech2Type) GetInlinkdscraddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInstatech2FieldInlinkdscraddrMask) >> RegisterInstatech2FieldInlinkdscraddrShift)
}

const (
	RegisterInstatech2FieldIndscrstateShift = 18
	RegisterInstatech2FieldIndscrstateMask  = 0xc0000
)

// GetIndscrstate reserved
func (r *RegisterInstatech2Type) GetIndscrstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInstatech2FieldIndscrstateMask) >> RegisterInstatech2FieldIndscrstateShift)
}

const (
	RegisterInstatech2FieldInstateShift = 20
	RegisterInstatech2FieldInstateMask  = 0x700000
)

// GetInstate reserved
func (r *RegisterInstatech2Type) GetInstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInstatech2FieldInstateMask) >> RegisterInstatech2FieldInstateShift)
}

// RegisterInsuceofdesaddrch2Type DMA_IN_SUC_EOF_DES_ADDR_CH2_REG.
type RegisterInsuceofdesaddrch2Type uint32

func (r *RegisterInsuceofdesaddrch2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInsuceofdesaddrch2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInsuceofdesaddrch2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInsuceofdesaddrch2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInsuceofdesaddrch2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInsuceofdesaddrch2FieldInsuceofdesaddrShift = 0
	RegisterInsuceofdesaddrch2FieldInsuceofdesaddrMask  = 0xffffffff
)

// GetInsuceofdesaddr This register stores the address of the inlink descriptor when the EOF bit in this descriptor is 1.
func (r *RegisterInsuceofdesaddrch2Type) GetInsuceofdesaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInsuceofdesaddrch2FieldInsuceofdesaddrMask) >> RegisterInsuceofdesaddrch2FieldInsuceofdesaddrShift)
}

// RegisterInerreofdesaddrch2Type DMA_IN_ERR_EOF_DES_ADDR_CH2_REG.
type RegisterInerreofdesaddrch2Type uint32

func (r *RegisterInerreofdesaddrch2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInerreofdesaddrch2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInerreofdesaddrch2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInerreofdesaddrch2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInerreofdesaddrch2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInerreofdesaddrch2FieldInerreofdesaddrShift = 0
	RegisterInerreofdesaddrch2FieldInerreofdesaddrMask  = 0xffffffff
)

// GetInerreofdesaddr This register stores the address of the inlink descriptor when there are some errors in current receiving data. Only used when peripheral is UHCI0.
func (r *RegisterInerreofdesaddrch2Type) GetInerreofdesaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInerreofdesaddrch2FieldInerreofdesaddrMask) >> RegisterInerreofdesaddrch2FieldInerreofdesaddrShift)
}

// RegisterIndscrch2Type DMA_IN_DSCR_CH2_REG.
type RegisterIndscrch2Type uint32

func (r *RegisterIndscrch2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIndscrch2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIndscrch2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIndscrch2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIndscrch2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIndscrch2FieldInlinkdscrShift = 0
	RegisterIndscrch2FieldInlinkdscrMask  = 0xffffffff
)

// GetInlinkdscr The address of the current inlink descriptor x.
func (r *RegisterIndscrch2Type) GetInlinkdscr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIndscrch2FieldInlinkdscrMask) >> RegisterIndscrch2FieldInlinkdscrShift)
}

// RegisterIndscrbf1ch2Type DMA_IN_DSCR_BF1_CH2_REG.
type RegisterIndscrbf1ch2Type uint32

func (r *RegisterIndscrbf1ch2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIndscrbf1ch2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIndscrbf1ch2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIndscrbf1ch2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIndscrbf1ch2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIndscrbf1ch2FieldInlinkdscrbf1Shift = 0
	RegisterIndscrbf1ch2FieldInlinkdscrbf1Mask  = 0xffffffff
)

// GetInlinkdscrbf1 The address of the second-to-last inlink descriptor x-2.
func (r *RegisterIndscrbf1ch2Type) GetInlinkdscrbf1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIndscrbf1ch2FieldInlinkdscrbf1Mask) >> RegisterIndscrbf1ch2FieldInlinkdscrbf1Shift)
}

// RegisterOutfifostatusch2Type DMA_OUTFIFO_STATUS_CH2_REG.
type RegisterOutfifostatusch2Type uint32

func (r *RegisterOutfifostatusch2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutfifostatusch2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutfifostatusch2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutfifostatusch2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutfifostatusch2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutfifostatusch2FieldOutfifofullShift = 0
	RegisterOutfifostatusch2FieldOutfifofullMask  = 0x1
)

// GetOutfifofull L1 Tx FIFO full signal for Tx channel 2.
func (r *RegisterOutfifostatusch2Type) GetOutfifofull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutfifostatusch2FieldOutfifofullMask) != 0
}

const (
	RegisterOutfifostatusch2FieldOutfifoemptyShift = 1
	RegisterOutfifostatusch2FieldOutfifoemptyMask  = 0x2
)

// GetOutfifoempty L1 Tx FIFO empty signal for Tx channel 2.
func (r *RegisterOutfifostatusch2Type) GetOutfifoempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutfifostatusch2FieldOutfifoemptyMask) != 0
}

const (
	RegisterOutfifostatusch2FieldOutfifocntShift = 2
	RegisterOutfifostatusch2FieldOutfifocntMask  = 0xfc
)

// GetOutfifocnt The register stores the byte number of the data in L1 Tx FIFO for Tx channel 2.
func (r *RegisterOutfifostatusch2Type) GetOutfifocnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutfifostatusch2FieldOutfifocntMask) >> RegisterOutfifostatusch2FieldOutfifocntShift)
}

const (
	RegisterOutfifostatusch2FieldOutremainunder1bShift = 23
	RegisterOutfifostatusch2FieldOutremainunder1bMask  = 0x800000
)

// GetOutremainunder1b reserved
func (r *RegisterOutfifostatusch2Type) GetOutremainunder1b() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutfifostatusch2FieldOutremainunder1bMask) != 0
}

const (
	RegisterOutfifostatusch2FieldOutremainunder2bShift = 24
	RegisterOutfifostatusch2FieldOutremainunder2bMask  = 0x1000000
)

// GetOutremainunder2b reserved
func (r *RegisterOutfifostatusch2Type) GetOutremainunder2b() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutfifostatusch2FieldOutremainunder2bMask) != 0
}

const (
	RegisterOutfifostatusch2FieldOutremainunder3bShift = 25
	RegisterOutfifostatusch2FieldOutremainunder3bMask  = 0x2000000
)

// GetOutremainunder3b reserved
func (r *RegisterOutfifostatusch2Type) GetOutremainunder3b() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutfifostatusch2FieldOutremainunder3bMask) != 0
}

const (
	RegisterOutfifostatusch2FieldOutremainunder4bShift = 26
	RegisterOutfifostatusch2FieldOutremainunder4bMask  = 0x4000000
)

// GetOutremainunder4b reserved
func (r *RegisterOutfifostatusch2Type) GetOutremainunder4b() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutfifostatusch2FieldOutremainunder4bMask) != 0
}

// RegisterOutpushch2Type DMA_OUT_PUSH_CH2_REG.
type RegisterOutpushch2Type uint32

func (r *RegisterOutpushch2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutpushch2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterOutpushch2Type) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1ff)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterOutpushch2Type) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1ff)&^mask)
}

func (r *RegisterOutpushch2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutpushch2FieldOutfifowdataShift = 0
	RegisterOutpushch2FieldOutfifowdataMask  = 0x1ff
)

// GetOutfifowdata This register stores the data that need to be pushed into DMA FIFO.
func (r *RegisterOutpushch2Type) GetOutfifowdata() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOutpushch2FieldOutfifowdataMask) >> RegisterOutpushch2FieldOutfifowdataShift)
}

// SetOutfifowdata This register stores the data that need to be pushed into DMA FIFO.
func (r *RegisterOutpushch2Type) SetOutfifowdata(value uint16) {
	volatile.StoreUint32((*uint32)(r), (uint32(value) << RegisterOutpushch2FieldOutfifowdataShift))
}

const (
	RegisterOutpushch2FieldOutfifopushShift = 9
	RegisterOutpushch2FieldOutfifopushMask  = 0x200
)

// GetOutfifopush Set this bit to push data into DMA FIFO.
func (r *RegisterOutpushch2Type) GetOutfifopush() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutpushch2FieldOutfifopushMask) != 0
}

// SetOutfifopush Set this bit to push data into DMA FIFO.
//
// SetOutfifopush sets the field, leaving the other action fields of the register as they are.
func (r *RegisterOutpushch2Type) SetOutfifopush() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1ff)|RegisterOutpushch2FieldOutfifopushMask)
}

// RegisterOutstatech2Type DMA_OUT_STATE_CH2_REG.
type RegisterOutstatech2Type uint32

func (r *RegisterOutstatech2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutstatech2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutstatech2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutstatech2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutstatech2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutstatech2FieldOutlinkdscraddrShift = 0
	RegisterOutstatech2FieldOutlinkdscraddrMask  = 0x3ffff
)

// GetOutlinkdscraddr This register stores the current outlink descriptor's address.
func (r *RegisterOutstatech2Type) GetOutlinkdscraddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutstatech2FieldOutlinkdscraddrMask) >> RegisterOutstatech2FieldOutlinkdscraddrShift)
}

const (
	RegisterOutstatech2FieldOutdscrstateShift = 18
	RegisterOutstatech2FieldOutdscrstateMask  = 0xc0000
)

// GetOutdscrstate reserved
func (r *RegisterOutstatech2Type) GetOutdscrstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutstatech2FieldOutdscrstateMask) >> RegisterOutstatech2FieldOutdscrstateShift)
}

const (
	RegisterOutstatech2FieldOutstateShift = 20
	RegisterOutstatech2FieldOutstateMask  = 0x700000
)

// GetOutstate reserved
func (r *RegisterOutstatech2Type) GetOutstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutstatech2FieldOutstateMask) >> RegisterOutstatech2FieldOutstateShift)
}

// RegisterOuteofbfrdesaddrch2Type DMA_OUT_EOF_BFR_DES_ADDR_CH2_REG.
type RegisterOuteofbfrdesaddrch2Type uint32

func (r *RegisterOuteofbfrdesaddrch2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOuteofbfrdesaddrch2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOuteofbfrdesaddrch2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOuteofbfrdesaddrch2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOuteofbfrdesaddrch2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOuteofbfrdesaddrch2FieldOuteofbfrdesaddrShift = 0
	RegisterOuteofbfrdesaddrch2FieldOuteofbfrdesaddrMask  = 0xffffffff
)

// GetOuteofbfrdesaddr This register stores the address of the outlink descriptor before the last outlink descriptor.
func (r *RegisterOuteofbfrdesaddrch2Type) GetOuteofbfrdesaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOuteofbfrdesaddrch2FieldOuteofbfrdesaddrMask) >> RegisterOuteofbfrdesaddrch2FieldOuteofbfrdesaddrShift)
}

// RegisterOutdscrch2Type DMA_OUT_DSCR_CH2_REG.
type RegisterOutdscrch2Type uint32

func (r *RegisterOutdscrch2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutdscrch2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutdscrch2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutdscrch2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutdscrch2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutdscrch2FieldOutlinkdscrShift = 0
	RegisterOutdscrch2FieldOutlinkdscrMask  = 0xffffffff
)

// GetOutlinkdscr The address of the current outlink descriptor y.
func (r *RegisterOutdscrch2Type) GetOutlinkdscr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutdscrch2FieldOutlinkdscrMask) >> RegisterOutdscrch2FieldOutlinkdscrShift)
}

// RegisterOutdscrbf0ch2Type DMA_OUT_DSCR_BF0_CH2_REG.
type RegisterOutdscrbf0ch2Type uint32

func (r *RegisterOutdscrbf0ch2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutdscrbf0ch2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutdscrbf0ch2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutdscrbf0ch2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutdscrbf0ch2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutdscrbf0ch2FieldOutlinkdscrbf0Shift = 0
	RegisterOutdscrbf0ch2FieldOutlinkdscrbf0Mask  = 0xffffffff
)

// GetOutlinkdscrbf0 The address of the last outlink descriptor y-1.
func (r *RegisterOutdscrbf0ch2Type) GetOutlinkdscrbf0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutdscrbf0ch2FieldOutlinkdscrbf0Mask) >> RegisterOutdscrbf0ch2FieldOutlinkdscrbf0Shift)
}

// RegisterOutdscrbf1ch2Type DMA_OUT_DSCR_BF1_CH2_REG.
type RegisterOutdscrbf1ch2Type uint32

func (r *RegisterOutdscrbf1ch2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutdscrbf1ch2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutdscrbf1ch2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutdscrbf1ch2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutdscrbf1ch2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutdscrbf1ch2FieldOutlinkdscrbf1Shift = 0
	RegisterOutdscrbf1ch2FieldOutlinkdscrbf1Mask  = 0xffffffff
)

// GetOutlinkdscrbf1 The address of the second-to-last inlink descriptor x-2.
func (r *RegisterOutdscrbf1ch2Type) GetOutlinkdscrbf1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutdscrbf1ch2FieldOutlinkdscrbf1Mask) >> RegisterOutdscrbf1ch2FieldOutlinkdscrbf1Shift)
}
