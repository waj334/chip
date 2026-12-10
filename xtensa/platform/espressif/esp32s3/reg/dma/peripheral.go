//go:build xtensa && lx7 && atomics && (esp32s3 || esp32s3qemu)

package dma

import (
	"unsafe"
	"volatile"
)

var (
	Dma = (*_dma)(unsafe.Pointer(uintptr(0x6003f000)))
)

type _dma struct {
	Inconf0ch          [5]RegisterInconf0chType
	Inintclrch         [5]RegisterInintclrchType
	Insuceofdesaddrch  [5]RegisterInsuceofdesaddrchType
	Inwightch          [5]RegisterInwightchType
	_                  [16]byte
	Outconf0ch         [5]RegisterOutconf0chType
	Outintclrch        [5]RegisterOutintclrchType
	Outeofdesaddrch    [5]RegisterOuteofdesaddrchType
	Outwightch         [5]RegisterOutwightchType
	_                  [784]byte
	Ahbtest            RegisterAhbtestType
	Pdconf             RegisterPdconfType
	Miscconf           RegisterMiscconfType
	Insramsizech       [5]RegisterInsramsizechType
	_                  [20]byte
	Extmemrejectaddr   RegisterExtmemrejectaddrType
	Extmemrejectst     RegisterExtmemrejectstType
	Extmemrejectintraw RegisterExtmemrejectintrawType
	Extmemrejectintst  RegisterExtmemrejectintstType
	Extmemrejectintena RegisterExtmemrejectintenaType
	Extmemrejectintclr RegisterExtmemrejectintclrType
	Date               RegisterDateType
}

func (p *_dma) Inconf1ch() *RegisterInconf1chType {
	return (*RegisterInconf1chType)(unsafe.Add(unsafe.Pointer(p), 0x4))
}

func (p *_dma) Inintrawch() *RegisterInintrawchType {
	return (*RegisterInintrawchType)(unsafe.Add(unsafe.Pointer(p), 0x8))
}

func (p *_dma) Inintstch() *RegisterInintstchType {
	return (*RegisterInintstchType)(unsafe.Add(unsafe.Pointer(p), 0xc))
}

func (p *_dma) Inintenach() *RegisterInintenachType {
	return (*RegisterInintenachType)(unsafe.Add(unsafe.Pointer(p), 0x10))
}

func (p *_dma) Infifostatusch() *RegisterInfifostatuschType {
	return (*RegisterInfifostatuschType)(unsafe.Add(unsafe.Pointer(p), 0x18))
}

func (p *_dma) Inpopch() *RegisterInpopchType {
	return (*RegisterInpopchType)(unsafe.Add(unsafe.Pointer(p), 0x1c))
}

func (p *_dma) Inlinkch() *RegisterInlinkchType {
	return (*RegisterInlinkchType)(unsafe.Add(unsafe.Pointer(p), 0x20))
}

func (p *_dma) Instatech() *RegisterInstatechType {
	return (*RegisterInstatechType)(unsafe.Add(unsafe.Pointer(p), 0x24))
}

func (p *_dma) Inerreofdesaddrch() *RegisterInerreofdesaddrchType {
	return (*RegisterInerreofdesaddrchType)(unsafe.Add(unsafe.Pointer(p), 0x2c))
}

func (p *_dma) Indscrch() *RegisterIndscrchType {
	return (*RegisterIndscrchType)(unsafe.Add(unsafe.Pointer(p), 0x30))
}

func (p *_dma) Indscrbf0ch() *RegisterIndscrbf0chType {
	return (*RegisterIndscrbf0chType)(unsafe.Add(unsafe.Pointer(p), 0x34))
}

func (p *_dma) Indscrbf1ch() *RegisterIndscrbf1chType {
	return (*RegisterIndscrbf1chType)(unsafe.Add(unsafe.Pointer(p), 0x38))
}

func (p *_dma) Inprich() *RegisterInprichType {
	return (*RegisterInprichType)(unsafe.Add(unsafe.Pointer(p), 0x44))
}

func (p *_dma) Inperiselch() *RegisterInperiselchType {
	return (*RegisterInperiselchType)(unsafe.Add(unsafe.Pointer(p), 0x48))
}

func (p *_dma) Outconf1ch() *RegisterOutconf1chType {
	return (*RegisterOutconf1chType)(unsafe.Add(unsafe.Pointer(p), 0x64))
}

func (p *_dma) Outintrawch() *RegisterOutintrawchType {
	return (*RegisterOutintrawchType)(unsafe.Add(unsafe.Pointer(p), 0x68))
}

func (p *_dma) Outintstch() *RegisterOutintstchType {
	return (*RegisterOutintstchType)(unsafe.Add(unsafe.Pointer(p), 0x6c))
}

func (p *_dma) Outintenach() *RegisterOutintenachType {
	return (*RegisterOutintenachType)(unsafe.Add(unsafe.Pointer(p), 0x70))
}

func (p *_dma) Outfifostatusch() *RegisterOutfifostatuschType {
	return (*RegisterOutfifostatuschType)(unsafe.Add(unsafe.Pointer(p), 0x78))
}

func (p *_dma) Outpushch() *RegisterOutpushchType {
	return (*RegisterOutpushchType)(unsafe.Add(unsafe.Pointer(p), 0x7c))
}

func (p *_dma) Outlinkch() *RegisterOutlinkchType {
	return (*RegisterOutlinkchType)(unsafe.Add(unsafe.Pointer(p), 0x80))
}

func (p *_dma) Outstatech() *RegisterOutstatechType {
	return (*RegisterOutstatechType)(unsafe.Add(unsafe.Pointer(p), 0x84))
}

func (p *_dma) Outeofbfrdesaddrch() *RegisterOuteofbfrdesaddrchType {
	return (*RegisterOuteofbfrdesaddrchType)(unsafe.Add(unsafe.Pointer(p), 0x8c))
}

func (p *_dma) Outdscrch() *RegisterOutdscrchType {
	return (*RegisterOutdscrchType)(unsafe.Add(unsafe.Pointer(p), 0x90))
}

func (p *_dma) Outdscrbf0ch() *RegisterOutdscrbf0chType {
	return (*RegisterOutdscrbf0chType)(unsafe.Add(unsafe.Pointer(p), 0x94))
}

func (p *_dma) Outdscrbf1ch() *RegisterOutdscrbf1chType {
	return (*RegisterOutdscrbf1chType)(unsafe.Add(unsafe.Pointer(p), 0x98))
}

func (p *_dma) Outprich() *RegisterOutprichType {
	return (*RegisterOutprichType)(unsafe.Add(unsafe.Pointer(p), 0xa4))
}

func (p *_dma) Outperiselch() *RegisterOutperiselchType {
	return (*RegisterOutperiselchType)(unsafe.Add(unsafe.Pointer(p), 0xa8))
}

func (p *_dma) Outsramsizech() *RegisterOutsramsizechType {
	return (*RegisterOutsramsizechType)(unsafe.Add(unsafe.Pointer(p), 0x3d0))
}

// RegisterInconf0chType Configure 0 register of Rx channel 0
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

// RegisterInconf1chType Configure 1 register of Rx channel 0
type RegisterInconf1chType uint32

func (r *RegisterInconf1chType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInconf1chType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInconf1chType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInconf1chType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInconf1chType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInconf1chFieldDmainfifofullthrsShift = 0
	RegisterInconf1chFieldDmainfifofullthrsMask  = 0xfff
)

// GetDmainfifofullthrs This register is used to generate the INFIFO_FULL_WM_INT interrupt when Rx channel 0 received byte number in Rx FIFO is up to the value of the register.
func (r *RegisterInconf1chType) GetDmainfifofullthrs() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterInconf1chFieldDmainfifofullthrsMask) >> RegisterInconf1chFieldDmainfifofullthrsShift)
}

// SetDmainfifofullthrs This register is used to generate the INFIFO_FULL_WM_INT interrupt when Rx channel 0 received byte number in Rx FIFO is up to the value of the register.
func (r *RegisterInconf1chType) SetDmainfifofullthrs(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInconf1chFieldDmainfifofullthrsMask)|(uint32(value)<<RegisterInconf1chFieldDmainfifofullthrsShift))
}

const (
	RegisterInconf1chFieldIncheckownerShift = 12
	RegisterInconf1chFieldIncheckownerMask  = 0x1000
)

// GetIncheckowner Set this bit to enable checking the owner attribute of the link descriptor.
func (r *RegisterInconf1chType) GetIncheckowner() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInconf1chFieldIncheckownerMask) != 0
}

// SetIncheckowner Set this bit to enable checking the owner attribute of the link descriptor.
func (r *RegisterInconf1chType) SetIncheckowner(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInconf1chFieldIncheckownerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInconf1chFieldIncheckownerMask)
	}
}

const (
	RegisterInconf1chFieldInextmembksizeShift = 13
	RegisterInconf1chFieldInextmembksizeMask  = 0x6000
)

// GetInextmembksize Block size of Rx channel 0 when DMA access external SRAM. 0: 16 bytes 1: 32 bytes 2/3:reserved
func (r *RegisterInconf1chType) GetInextmembksize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInconf1chFieldInextmembksizeMask) >> RegisterInconf1chFieldInextmembksizeShift)
}

// SetInextmembksize Block size of Rx channel 0 when DMA access external SRAM. 0: 16 bytes 1: 32 bytes 2/3:reserved
func (r *RegisterInconf1chType) SetInextmembksize(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInconf1chFieldInextmembksizeMask)|(uint32(value)<<RegisterInconf1chFieldInextmembksizeShift))
}

// RegisterInintrawchType Raw status interrupt of Rx channel 0
type RegisterInintrawchType uint32

func (r *RegisterInintrawchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInintrawchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInintrawchType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInintrawchType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInintrawchType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInintrawchFieldIndoneShift = 0
	RegisterInintrawchFieldIndoneMask  = 0x1
)

// GetIndone The raw interrupt bit turns to high level when the last data pointed by one inlink descriptor has been received for Rx channel 0.
func (r *RegisterInintrawchType) GetIndone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInintrawchFieldIndoneMask) != 0
}

// SetIndone The raw interrupt bit turns to high level when the last data pointed by one inlink descriptor has been received for Rx channel 0.
func (r *RegisterInintrawchType) SetIndone(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInintrawchFieldIndoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInintrawchFieldIndoneMask)
	}
}

const (
	RegisterInintrawchFieldInsuceofShift = 1
	RegisterInintrawchFieldInsuceofMask  = 0x2
)

// GetInsuceof The raw interrupt bit turns to high level when the last data pointed by one inlink descriptor has been received for Rx channel 0. For UHCI0, the raw interrupt bit turns to high level when the last data pointed by one inlink descriptor has been received and no data error is detected for Rx channel 0.
func (r *RegisterInintrawchType) GetInsuceof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInintrawchFieldInsuceofMask) != 0
}

// SetInsuceof The raw interrupt bit turns to high level when the last data pointed by one inlink descriptor has been received for Rx channel 0. For UHCI0, the raw interrupt bit turns to high level when the last data pointed by one inlink descriptor has been received and no data error is detected for Rx channel 0.
func (r *RegisterInintrawchType) SetInsuceof(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInintrawchFieldInsuceofMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInintrawchFieldInsuceofMask)
	}
}

const (
	RegisterInintrawchFieldInerreofShift = 2
	RegisterInintrawchFieldInerreofMask  = 0x4
)

// GetInerreof The raw interrupt bit turns to high level when data error is detected only in the case that the peripheral is UHCI0 for Rx channel 0. For other peripherals, this raw interrupt is reserved.
func (r *RegisterInintrawchType) GetInerreof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInintrawchFieldInerreofMask) != 0
}

// SetInerreof The raw interrupt bit turns to high level when data error is detected only in the case that the peripheral is UHCI0 for Rx channel 0. For other peripherals, this raw interrupt is reserved.
func (r *RegisterInintrawchType) SetInerreof(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInintrawchFieldInerreofMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInintrawchFieldInerreofMask)
	}
}

const (
	RegisterInintrawchFieldIndscrerrShift = 3
	RegisterInintrawchFieldIndscrerrMask  = 0x8
)

// GetIndscrerr The raw interrupt bit turns to high level when detecting inlink descriptor error, including owner error, the second and third word error of inlink descriptor for Rx channel 0.
func (r *RegisterInintrawchType) GetIndscrerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInintrawchFieldIndscrerrMask) != 0
}

// SetIndscrerr The raw interrupt bit turns to high level when detecting inlink descriptor error, including owner error, the second and third word error of inlink descriptor for Rx channel 0.
func (r *RegisterInintrawchType) SetIndscrerr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInintrawchFieldIndscrerrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInintrawchFieldIndscrerrMask)
	}
}

const (
	RegisterInintrawchFieldIndscremptyShift = 4
	RegisterInintrawchFieldIndscremptyMask  = 0x10
)

// GetIndscrempty The raw interrupt bit turns to high level when Rx buffer pointed by inlink is full and receiving data is not completed, but there is no more inlink for Rx channel 0.
func (r *RegisterInintrawchType) GetIndscrempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInintrawchFieldIndscremptyMask) != 0
}

// SetIndscrempty The raw interrupt bit turns to high level when Rx buffer pointed by inlink is full and receiving data is not completed, but there is no more inlink for Rx channel 0.
func (r *RegisterInintrawchType) SetIndscrempty(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInintrawchFieldIndscremptyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInintrawchFieldIndscremptyMask)
	}
}

const (
	RegisterInintrawchFieldInfifofullwmShift = 5
	RegisterInintrawchFieldInfifofullwmMask  = 0x20
)

// GetInfifofullwm The raw interrupt bit turns to high level when received data byte number is up to threshold configured by REG_DMA_INFIFO_FULL_THRS_CH0 in Rx FIFO of channel 0.
func (r *RegisterInintrawchType) GetInfifofullwm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInintrawchFieldInfifofullwmMask) != 0
}

// SetInfifofullwm The raw interrupt bit turns to high level when received data byte number is up to threshold configured by REG_DMA_INFIFO_FULL_THRS_CH0 in Rx FIFO of channel 0.
func (r *RegisterInintrawchType) SetInfifofullwm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInintrawchFieldInfifofullwmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInintrawchFieldInfifofullwmMask)
	}
}

const (
	RegisterInintrawchFieldInfifoovfl1Shift = 6
	RegisterInintrawchFieldInfifoovfl1Mask  = 0x40
)

// GetInfifoovfl1 This raw interrupt bit turns to high level when level 1 fifo of Rx channel 0 is overflow.
func (r *RegisterInintrawchType) GetInfifoovfl1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInintrawchFieldInfifoovfl1Mask) != 0
}

// SetInfifoovfl1 This raw interrupt bit turns to high level when level 1 fifo of Rx channel 0 is overflow.
func (r *RegisterInintrawchType) SetInfifoovfl1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInintrawchFieldInfifoovfl1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInintrawchFieldInfifoovfl1Mask)
	}
}

const (
	RegisterInintrawchFieldInfifoudfl1Shift = 7
	RegisterInintrawchFieldInfifoudfl1Mask  = 0x80
)

// GetInfifoudfl1 This raw interrupt bit turns to high level when level 1 fifo of Rx channel 0 is underflow.
func (r *RegisterInintrawchType) GetInfifoudfl1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInintrawchFieldInfifoudfl1Mask) != 0
}

// SetInfifoudfl1 This raw interrupt bit turns to high level when level 1 fifo of Rx channel 0 is underflow.
func (r *RegisterInintrawchType) SetInfifoudfl1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInintrawchFieldInfifoudfl1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInintrawchFieldInfifoudfl1Mask)
	}
}

const (
	RegisterInintrawchFieldInfifoovfl3Shift = 8
	RegisterInintrawchFieldInfifoovfl3Mask  = 0x100
)

// GetInfifoovfl3 This raw interrupt bit turns to high level when level 3 fifo of Rx channel 0 is overflow.
func (r *RegisterInintrawchType) GetInfifoovfl3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInintrawchFieldInfifoovfl3Mask) != 0
}

// SetInfifoovfl3 This raw interrupt bit turns to high level when level 3 fifo of Rx channel 0 is overflow.
func (r *RegisterInintrawchType) SetInfifoovfl3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInintrawchFieldInfifoovfl3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInintrawchFieldInfifoovfl3Mask)
	}
}

const (
	RegisterInintrawchFieldInfifoudfl3Shift = 9
	RegisterInintrawchFieldInfifoudfl3Mask  = 0x200
)

// GetInfifoudfl3 This raw interrupt bit turns to high level when level 3 fifo of Rx channel 0 is underflow.
func (r *RegisterInintrawchType) GetInfifoudfl3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInintrawchFieldInfifoudfl3Mask) != 0
}

// SetInfifoudfl3 This raw interrupt bit turns to high level when level 3 fifo of Rx channel 0 is underflow.
func (r *RegisterInintrawchType) SetInfifoudfl3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInintrawchFieldInfifoudfl3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInintrawchFieldInfifoudfl3Mask)
	}
}

// RegisterInintstchType Masked interrupt of Rx channel 0
type RegisterInintstchType uint32

func (r *RegisterInintstchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInintstchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInintstchType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInintstchType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInintstchType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInintstchFieldIndoneShift = 0
	RegisterInintstchFieldIndoneMask  = 0x1
)

// GetIndone The raw interrupt status bit for the IN_DONE_CH_INT interrupt.
func (r *RegisterInintstchType) GetIndone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInintstchFieldIndoneMask) != 0
}

const (
	RegisterInintstchFieldInsuceofShift = 1
	RegisterInintstchFieldInsuceofMask  = 0x2
)

// GetInsuceof The raw interrupt status bit for the IN_SUC_EOF_CH_INT interrupt.
func (r *RegisterInintstchType) GetInsuceof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInintstchFieldInsuceofMask) != 0
}

const (
	RegisterInintstchFieldInerreofShift = 2
	RegisterInintstchFieldInerreofMask  = 0x4
)

// GetInerreof The raw interrupt status bit for the IN_ERR_EOF_CH_INT interrupt.
func (r *RegisterInintstchType) GetInerreof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInintstchFieldInerreofMask) != 0
}

const (
	RegisterInintstchFieldIndscrerrShift = 3
	RegisterInintstchFieldIndscrerrMask  = 0x8
)

// GetIndscrerr The raw interrupt status bit for the IN_DSCR_ERR_CH_INT interrupt.
func (r *RegisterInintstchType) GetIndscrerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInintstchFieldIndscrerrMask) != 0
}

const (
	RegisterInintstchFieldIndscremptyShift = 4
	RegisterInintstchFieldIndscremptyMask  = 0x10
)

// GetIndscrempty The raw interrupt status bit for the IN_DSCR_EMPTY_CH_INT interrupt.
func (r *RegisterInintstchType) GetIndscrempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInintstchFieldIndscremptyMask) != 0
}

const (
	RegisterInintstchFieldInfifofullwmShift = 5
	RegisterInintstchFieldInfifofullwmMask  = 0x20
)

// GetInfifofullwm The raw interrupt status bit for the INFIFO_FULL_WM_CH_INT interrupt.
func (r *RegisterInintstchType) GetInfifofullwm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInintstchFieldInfifofullwmMask) != 0
}

const (
	RegisterInintstchFieldInfifoovfl1Shift = 6
	RegisterInintstchFieldInfifoovfl1Mask  = 0x40
)

// GetInfifoovfl1 The raw interrupt status bit for the INFIFO_OVF_L1_CH_INT interrupt.
func (r *RegisterInintstchType) GetInfifoovfl1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInintstchFieldInfifoovfl1Mask) != 0
}

const (
	RegisterInintstchFieldInfifoudfl1Shift = 7
	RegisterInintstchFieldInfifoudfl1Mask  = 0x80
)

// GetInfifoudfl1 The raw interrupt status bit for the INFIFO_UDF_L1_CH_INT interrupt.
func (r *RegisterInintstchType) GetInfifoudfl1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInintstchFieldInfifoudfl1Mask) != 0
}

const (
	RegisterInintstchFieldInfifoovfl3Shift = 8
	RegisterInintstchFieldInfifoovfl3Mask  = 0x100
)

// GetInfifoovfl3 The raw interrupt status bit for the INFIFO_OVF_L3_CH_INT interrupt.
func (r *RegisterInintstchType) GetInfifoovfl3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInintstchFieldInfifoovfl3Mask) != 0
}

const (
	RegisterInintstchFieldInfifoudfl3Shift = 9
	RegisterInintstchFieldInfifoudfl3Mask  = 0x200
)

// GetInfifoudfl3 The raw interrupt status bit for the INFIFO_UDF_L3_CH_INT interrupt.
func (r *RegisterInintstchType) GetInfifoudfl3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInintstchFieldInfifoudfl3Mask) != 0
}

// RegisterInintenachType Interrupt enable bits of Rx channel 0
type RegisterInintenachType uint32

func (r *RegisterInintenachType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInintenachType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInintenachType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInintenachType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInintenachType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInintenachFieldIndoneShift = 0
	RegisterInintenachFieldIndoneMask  = 0x1
)

// GetIndone The interrupt enable bit for the IN_DONE_CH_INT interrupt.
func (r *RegisterInintenachType) GetIndone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInintenachFieldIndoneMask) != 0
}

// SetIndone The interrupt enable bit for the IN_DONE_CH_INT interrupt.
func (r *RegisterInintenachType) SetIndone(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInintenachFieldIndoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInintenachFieldIndoneMask)
	}
}

const (
	RegisterInintenachFieldInsuceofShift = 1
	RegisterInintenachFieldInsuceofMask  = 0x2
)

// GetInsuceof The interrupt enable bit for the IN_SUC_EOF_CH_INT interrupt.
func (r *RegisterInintenachType) GetInsuceof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInintenachFieldInsuceofMask) != 0
}

// SetInsuceof The interrupt enable bit for the IN_SUC_EOF_CH_INT interrupt.
func (r *RegisterInintenachType) SetInsuceof(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInintenachFieldInsuceofMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInintenachFieldInsuceofMask)
	}
}

const (
	RegisterInintenachFieldInerreofShift = 2
	RegisterInintenachFieldInerreofMask  = 0x4
)

// GetInerreof The interrupt enable bit for the IN_ERR_EOF_CH_INT interrupt.
func (r *RegisterInintenachType) GetInerreof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInintenachFieldInerreofMask) != 0
}

// SetInerreof The interrupt enable bit for the IN_ERR_EOF_CH_INT interrupt.
func (r *RegisterInintenachType) SetInerreof(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInintenachFieldInerreofMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInintenachFieldInerreofMask)
	}
}

const (
	RegisterInintenachFieldIndscrerrShift = 3
	RegisterInintenachFieldIndscrerrMask  = 0x8
)

// GetIndscrerr The interrupt enable bit for the IN_DSCR_ERR_CH_INT interrupt.
func (r *RegisterInintenachType) GetIndscrerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInintenachFieldIndscrerrMask) != 0
}

// SetIndscrerr The interrupt enable bit for the IN_DSCR_ERR_CH_INT interrupt.
func (r *RegisterInintenachType) SetIndscrerr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInintenachFieldIndscrerrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInintenachFieldIndscrerrMask)
	}
}

const (
	RegisterInintenachFieldIndscremptyShift = 4
	RegisterInintenachFieldIndscremptyMask  = 0x10
)

// GetIndscrempty The interrupt enable bit for the IN_DSCR_EMPTY_CH_INT interrupt.
func (r *RegisterInintenachType) GetIndscrempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInintenachFieldIndscremptyMask) != 0
}

// SetIndscrempty The interrupt enable bit for the IN_DSCR_EMPTY_CH_INT interrupt.
func (r *RegisterInintenachType) SetIndscrempty(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInintenachFieldIndscremptyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInintenachFieldIndscremptyMask)
	}
}

const (
	RegisterInintenachFieldInfifofullwmShift = 5
	RegisterInintenachFieldInfifofullwmMask  = 0x20
)

// GetInfifofullwm The interrupt enable bit for the INFIFO_FULL_WM_CH_INT interrupt.
func (r *RegisterInintenachType) GetInfifofullwm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInintenachFieldInfifofullwmMask) != 0
}

// SetInfifofullwm The interrupt enable bit for the INFIFO_FULL_WM_CH_INT interrupt.
func (r *RegisterInintenachType) SetInfifofullwm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInintenachFieldInfifofullwmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInintenachFieldInfifofullwmMask)
	}
}

const (
	RegisterInintenachFieldInfifoovfl1Shift = 6
	RegisterInintenachFieldInfifoovfl1Mask  = 0x40
)

// GetInfifoovfl1 The interrupt enable bit for the INFIFO_OVF_L1_CH_INT interrupt.
func (r *RegisterInintenachType) GetInfifoovfl1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInintenachFieldInfifoovfl1Mask) != 0
}

// SetInfifoovfl1 The interrupt enable bit for the INFIFO_OVF_L1_CH_INT interrupt.
func (r *RegisterInintenachType) SetInfifoovfl1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInintenachFieldInfifoovfl1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInintenachFieldInfifoovfl1Mask)
	}
}

const (
	RegisterInintenachFieldInfifoudfl1Shift = 7
	RegisterInintenachFieldInfifoudfl1Mask  = 0x80
)

// GetInfifoudfl1 The interrupt enable bit for the INFIFO_UDF_L1_CH_INT interrupt.
func (r *RegisterInintenachType) GetInfifoudfl1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInintenachFieldInfifoudfl1Mask) != 0
}

// SetInfifoudfl1 The interrupt enable bit for the INFIFO_UDF_L1_CH_INT interrupt.
func (r *RegisterInintenachType) SetInfifoudfl1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInintenachFieldInfifoudfl1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInintenachFieldInfifoudfl1Mask)
	}
}

const (
	RegisterInintenachFieldInfifoovfl3Shift = 8
	RegisterInintenachFieldInfifoovfl3Mask  = 0x100
)

// GetInfifoovfl3 The interrupt enable bit for the INFIFO_OVF_L3_CH_INT interrupt.
func (r *RegisterInintenachType) GetInfifoovfl3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInintenachFieldInfifoovfl3Mask) != 0
}

// SetInfifoovfl3 The interrupt enable bit for the INFIFO_OVF_L3_CH_INT interrupt.
func (r *RegisterInintenachType) SetInfifoovfl3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInintenachFieldInfifoovfl3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInintenachFieldInfifoovfl3Mask)
	}
}

const (
	RegisterInintenachFieldInfifoudfl3Shift = 9
	RegisterInintenachFieldInfifoudfl3Mask  = 0x200
)

// GetInfifoudfl3 The interrupt enable bit for the INFIFO_UDF_L3_CH_INT interrupt.
func (r *RegisterInintenachType) GetInfifoudfl3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInintenachFieldInfifoudfl3Mask) != 0
}

// SetInfifoudfl3 The interrupt enable bit for the INFIFO_UDF_L3_CH_INT interrupt.
func (r *RegisterInintenachType) SetInfifoudfl3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInintenachFieldInfifoudfl3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInintenachFieldInfifoudfl3Mask)
	}
}

// RegisterInintclrchType Interrupt clear bits of Rx channel 0
type RegisterInintclrchType uint32

func (r *RegisterInintclrchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInintclrchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInintclrchType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInintclrchType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInintclrchType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInintclrchFieldIndoneShift = 0
	RegisterInintclrchFieldIndoneMask  = 0x1
)

// SetIndone Set this bit to clear the IN_DONE_CH_INT interrupt.
func (r *RegisterInintclrchType) SetIndone(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInintclrchFieldIndoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInintclrchFieldIndoneMask)
	}
}

const (
	RegisterInintclrchFieldInsuceofShift = 1
	RegisterInintclrchFieldInsuceofMask  = 0x2
)

// SetInsuceof Set this bit to clear the IN_SUC_EOF_CH_INT interrupt.
func (r *RegisterInintclrchType) SetInsuceof(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInintclrchFieldInsuceofMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInintclrchFieldInsuceofMask)
	}
}

const (
	RegisterInintclrchFieldInerreofShift = 2
	RegisterInintclrchFieldInerreofMask  = 0x4
)

// SetInerreof Set this bit to clear the IN_ERR_EOF_CH_INT interrupt.
func (r *RegisterInintclrchType) SetInerreof(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInintclrchFieldInerreofMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInintclrchFieldInerreofMask)
	}
}

const (
	RegisterInintclrchFieldIndscrerrShift = 3
	RegisterInintclrchFieldIndscrerrMask  = 0x8
)

// SetIndscrerr Set this bit to clear the IN_DSCR_ERR_CH_INT interrupt.
func (r *RegisterInintclrchType) SetIndscrerr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInintclrchFieldIndscrerrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInintclrchFieldIndscrerrMask)
	}
}

const (
	RegisterInintclrchFieldIndscremptyShift = 4
	RegisterInintclrchFieldIndscremptyMask  = 0x10
)

// SetIndscrempty Set this bit to clear the IN_DSCR_EMPTY_CH_INT interrupt.
func (r *RegisterInintclrchType) SetIndscrempty(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInintclrchFieldIndscremptyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInintclrchFieldIndscremptyMask)
	}
}

const (
	RegisterInintclrchFieldDmainfifofullwmShift = 5
	RegisterInintclrchFieldDmainfifofullwmMask  = 0x20
)

// SetDmainfifofullwm Set this bit to clear the INFIFO_FULL_WM_CH_INT interrupt.
func (r *RegisterInintclrchType) SetDmainfifofullwm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInintclrchFieldDmainfifofullwmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInintclrchFieldDmainfifofullwmMask)
	}
}

const (
	RegisterInintclrchFieldInfifoovfl1Shift = 6
	RegisterInintclrchFieldInfifoovfl1Mask  = 0x40
)

// SetInfifoovfl1 Set this bit to clear the INFIFO_OVF_L1_CH_INT interrupt.
func (r *RegisterInintclrchType) SetInfifoovfl1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInintclrchFieldInfifoovfl1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInintclrchFieldInfifoovfl1Mask)
	}
}

const (
	RegisterInintclrchFieldInfifoudfl1Shift = 7
	RegisterInintclrchFieldInfifoudfl1Mask  = 0x80
)

// SetInfifoudfl1 Set this bit to clear the INFIFO_UDF_L1_CH_INT interrupt.
func (r *RegisterInintclrchType) SetInfifoudfl1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInintclrchFieldInfifoudfl1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInintclrchFieldInfifoudfl1Mask)
	}
}

const (
	RegisterInintclrchFieldInfifoovfl3Shift = 8
	RegisterInintclrchFieldInfifoovfl3Mask  = 0x100
)

// SetInfifoovfl3 Set this bit to clear the INFIFO_OVF_L3_CH_INT interrupt.
func (r *RegisterInintclrchType) SetInfifoovfl3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInintclrchFieldInfifoovfl3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInintclrchFieldInfifoovfl3Mask)
	}
}

const (
	RegisterInintclrchFieldInfifoudfl3Shift = 9
	RegisterInintclrchFieldInfifoudfl3Mask  = 0x200
)

// SetInfifoudfl3 Set this bit to clear the INFIFO_UDF_L3_CH_INT interrupt.
func (r *RegisterInintclrchType) SetInfifoudfl3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInintclrchFieldInfifoudfl3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInintclrchFieldInfifoudfl3Mask)
	}
}

// RegisterInfifostatuschType Receive FIFO status of Rx channel 0
type RegisterInfifostatuschType uint32

func (r *RegisterInfifostatuschType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInfifostatuschType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInfifostatuschType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInfifostatuschType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInfifostatuschType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInfifostatuschFieldInfifofulll1Shift = 0
	RegisterInfifostatuschFieldInfifofulll1Mask  = 0x1
)

// GetInfifofulll1 L1 Rx FIFO full signal for Rx channel 0.
func (r *RegisterInfifostatuschType) GetInfifofulll1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInfifostatuschFieldInfifofulll1Mask) != 0
}

const (
	RegisterInfifostatuschFieldInfifoemptyl1Shift = 1
	RegisterInfifostatuschFieldInfifoemptyl1Mask  = 0x2
)

// GetInfifoemptyl1 L1 Rx FIFO empty signal for Rx channel 0.
func (r *RegisterInfifostatuschType) GetInfifoemptyl1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInfifostatuschFieldInfifoemptyl1Mask) != 0
}

const (
	RegisterInfifostatuschFieldInfifofulll2Shift = 2
	RegisterInfifostatuschFieldInfifofulll2Mask  = 0x4
)

// GetInfifofulll2 L2 Rx FIFO full signal for Rx channel 0.
func (r *RegisterInfifostatuschType) GetInfifofulll2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInfifostatuschFieldInfifofulll2Mask) != 0
}

const (
	RegisterInfifostatuschFieldInfifoemptyl2Shift = 3
	RegisterInfifostatuschFieldInfifoemptyl2Mask  = 0x8
)

// GetInfifoemptyl2 L2 Rx FIFO empty signal for Rx channel 0.
func (r *RegisterInfifostatuschType) GetInfifoemptyl2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInfifostatuschFieldInfifoemptyl2Mask) != 0
}

const (
	RegisterInfifostatuschFieldInfifofulll3Shift = 4
	RegisterInfifostatuschFieldInfifofulll3Mask  = 0x10
)

// GetInfifofulll3 L3 Rx FIFO full signal for Rx channel 0.
func (r *RegisterInfifostatuschType) GetInfifofulll3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInfifostatuschFieldInfifofulll3Mask) != 0
}

const (
	RegisterInfifostatuschFieldInfifoemptyl3Shift = 5
	RegisterInfifostatuschFieldInfifoemptyl3Mask  = 0x20
)

// GetInfifoemptyl3 L3 Rx FIFO empty signal for Rx channel 0.
func (r *RegisterInfifostatuschType) GetInfifoemptyl3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInfifostatuschFieldInfifoemptyl3Mask) != 0
}

const (
	RegisterInfifostatuschFieldInfifocntl1Shift = 6
	RegisterInfifostatuschFieldInfifocntl1Mask  = 0xfc0
)

// GetInfifocntl1 The register stores the byte number of the data in L1 Rx FIFO for Rx channel 0.
func (r *RegisterInfifostatuschType) GetInfifocntl1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInfifostatuschFieldInfifocntl1Mask) >> RegisterInfifostatuschFieldInfifocntl1Shift)
}

const (
	RegisterInfifostatuschFieldInfifocntl2Shift = 12
	RegisterInfifostatuschFieldInfifocntl2Mask  = 0x7f000
)

// GetInfifocntl2 The register stores the byte number of the data in L2 Rx FIFO for Rx channel 0.
func (r *RegisterInfifostatuschType) GetInfifocntl2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInfifostatuschFieldInfifocntl2Mask) >> RegisterInfifostatuschFieldInfifocntl2Shift)
}

const (
	RegisterInfifostatuschFieldInfifocntl3Shift = 19
	RegisterInfifostatuschFieldInfifocntl3Mask  = 0xf80000
)

// GetInfifocntl3 The register stores the byte number of the data in L3 Rx FIFO for Rx channel 0.
func (r *RegisterInfifostatuschType) GetInfifocntl3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInfifostatuschFieldInfifocntl3Mask) >> RegisterInfifostatuschFieldInfifocntl3Shift)
}

const (
	RegisterInfifostatuschFieldInremainunder1bl3Shift = 24
	RegisterInfifostatuschFieldInremainunder1bl3Mask  = 0x1000000
)

// GetInremainunder1bl3 reserved
func (r *RegisterInfifostatuschType) GetInremainunder1bl3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInfifostatuschFieldInremainunder1bl3Mask) != 0
}

const (
	RegisterInfifostatuschFieldInremainunder2bl3Shift = 25
	RegisterInfifostatuschFieldInremainunder2bl3Mask  = 0x2000000
)

// GetInremainunder2bl3 reserved
func (r *RegisterInfifostatuschType) GetInremainunder2bl3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInfifostatuschFieldInremainunder2bl3Mask) != 0
}

const (
	RegisterInfifostatuschFieldInremainunder3bl3Shift = 26
	RegisterInfifostatuschFieldInremainunder3bl3Mask  = 0x4000000
)

// GetInremainunder3bl3 reserved
func (r *RegisterInfifostatuschType) GetInremainunder3bl3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInfifostatuschFieldInremainunder3bl3Mask) != 0
}

const (
	RegisterInfifostatuschFieldInremainunder4bl3Shift = 27
	RegisterInfifostatuschFieldInremainunder4bl3Mask  = 0x8000000
)

// GetInremainunder4bl3 reserved
func (r *RegisterInfifostatuschType) GetInremainunder4bl3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInfifostatuschFieldInremainunder4bl3Mask) != 0
}

const (
	RegisterInfifostatuschFieldInbufhungryShift = 28
	RegisterInfifostatuschFieldInbufhungryMask  = 0x10000000
)

// GetInbufhungry reserved
func (r *RegisterInfifostatuschType) GetInbufhungry() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInfifostatuschFieldInbufhungryMask) != 0
}

// RegisterInpopchType Pop control register of Rx channel 0
type RegisterInpopchType uint32

func (r *RegisterInpopchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInpopchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInpopchType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInpopchType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInpopchType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInpopchFieldInfifordataShift = 0
	RegisterInpopchFieldInfifordataMask  = 0xfff
)

// GetInfifordata This register stores the data popping from DMA FIFO.
func (r *RegisterInpopchType) GetInfifordata() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterInpopchFieldInfifordataMask) >> RegisterInpopchFieldInfifordataShift)
}

const (
	RegisterInpopchFieldInfifopopShift = 12
	RegisterInpopchFieldInfifopopMask  = 0x1000
)

// GetInfifopop Set this bit to pop data from DMA FIFO.
func (r *RegisterInpopchType) GetInfifopop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInpopchFieldInfifopopMask) != 0
}

// SetInfifopop Set this bit to pop data from DMA FIFO.
func (r *RegisterInpopchType) SetInfifopop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInpopchFieldInfifopopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInpopchFieldInfifopopMask)
	}
}

// RegisterInlinkchType Link descriptor configure and control register of Rx channel 0
type RegisterInlinkchType uint32

func (r *RegisterInlinkchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInlinkchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInlinkchType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInlinkchType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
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
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInlinkchFieldInlinkaddrMask)|(uint32(value)<<RegisterInlinkchFieldInlinkaddrShift))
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
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInlinkchFieldInlinkautoretMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInlinkchFieldInlinkautoretMask)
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
func (r *RegisterInlinkchType) SetInlinkstop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInlinkchFieldInlinkstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInlinkchFieldInlinkstopMask)
	}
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
func (r *RegisterInlinkchType) SetInlinkstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInlinkchFieldInlinkstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInlinkchFieldInlinkstartMask)
	}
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
func (r *RegisterInlinkchType) SetInlinkrestart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInlinkchFieldInlinkrestartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInlinkchFieldInlinkrestartMask)
	}
}

const (
	RegisterInlinkchFieldInlinkparkShift = 24
	RegisterInlinkchFieldInlinkparkMask  = 0x1000000
)

// GetInlinkpark 1: the inlink descriptor's FSM is in idle state. 0: the inlink descriptor's FSM is working.
func (r *RegisterInlinkchType) GetInlinkpark() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInlinkchFieldInlinkparkMask) != 0
}

// RegisterInstatechType Receive status of Rx channel 0
type RegisterInstatechType uint32

func (r *RegisterInstatechType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInstatechType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInstatechType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInstatechType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInstatechType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInstatechFieldInlinkdscraddrShift = 0
	RegisterInstatechFieldInlinkdscraddrMask  = 0x3ffff
)

// GetInlinkdscraddr This register stores the current inlink descriptor's address.
func (r *RegisterInstatechType) GetInlinkdscraddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInstatechFieldInlinkdscraddrMask) >> RegisterInstatechFieldInlinkdscraddrShift)
}

const (
	RegisterInstatechFieldIndscrstateShift = 18
	RegisterInstatechFieldIndscrstateMask  = 0xc0000
)

// GetIndscrstate reserved
func (r *RegisterInstatechType) GetIndscrstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInstatechFieldIndscrstateMask) >> RegisterInstatechFieldIndscrstateShift)
}

const (
	RegisterInstatechFieldInstateShift = 20
	RegisterInstatechFieldInstateMask  = 0x700000
)

// GetInstate reserved
func (r *RegisterInstatechType) GetInstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInstatechFieldInstateMask) >> RegisterInstatechFieldInstateShift)
}

// RegisterInsuceofdesaddrchType Inlink descriptor address when EOF occurs of Rx channel 0
type RegisterInsuceofdesaddrchType uint32

func (r *RegisterInsuceofdesaddrchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInsuceofdesaddrchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInsuceofdesaddrchType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInsuceofdesaddrchType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInsuceofdesaddrchType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInsuceofdesaddrchFieldInsuceofdesaddrShift = 0
	RegisterInsuceofdesaddrchFieldInsuceofdesaddrMask  = 0xffffffff
)

// GetInsuceofdesaddr This register stores the address of the inlink descriptor when the EOF bit in this descriptor is 1.
func (r *RegisterInsuceofdesaddrchType) GetInsuceofdesaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInsuceofdesaddrchFieldInsuceofdesaddrMask) >> RegisterInsuceofdesaddrchFieldInsuceofdesaddrShift)
}

// RegisterInerreofdesaddrchType Inlink descriptor address when errors occur of Rx channel 0
type RegisterInerreofdesaddrchType uint32

func (r *RegisterInerreofdesaddrchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInerreofdesaddrchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInerreofdesaddrchType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInerreofdesaddrchType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInerreofdesaddrchType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInerreofdesaddrchFieldInerreofdesaddrShift = 0
	RegisterInerreofdesaddrchFieldInerreofdesaddrMask  = 0xffffffff
)

// GetInerreofdesaddr This register stores the address of the inlink descriptor when there are some errors in current receiving data. Only used when peripheral is UHCI0.
func (r *RegisterInerreofdesaddrchType) GetInerreofdesaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInerreofdesaddrchFieldInerreofdesaddrMask) >> RegisterInerreofdesaddrchFieldInerreofdesaddrShift)
}

// RegisterIndscrchType Current inlink descriptor address of Rx channel 0
type RegisterIndscrchType uint32

func (r *RegisterIndscrchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIndscrchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIndscrchType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIndscrchType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIndscrchType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIndscrchFieldInlinkdscrShift = 0
	RegisterIndscrchFieldInlinkdscrMask  = 0xffffffff
)

// GetInlinkdscr The address of the current inlink descriptor x.
func (r *RegisterIndscrchType) GetInlinkdscr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIndscrchFieldInlinkdscrMask) >> RegisterIndscrchFieldInlinkdscrShift)
}

// RegisterIndscrbf0chType The last inlink descriptor address of Rx channel 0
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

// RegisterIndscrbf1chType The second-to-last inlink descriptor address of Rx channel 0
type RegisterIndscrbf1chType uint32

func (r *RegisterIndscrbf1chType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIndscrbf1chType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIndscrbf1chType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIndscrbf1chType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIndscrbf1chType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIndscrbf1chFieldInlinkdscrbf1Shift = 0
	RegisterIndscrbf1chFieldInlinkdscrbf1Mask  = 0xffffffff
)

// GetInlinkdscrbf1 The address of the second-to-last inlink descriptor x-2.
func (r *RegisterIndscrbf1chType) GetInlinkdscrbf1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIndscrbf1chFieldInlinkdscrbf1Mask) >> RegisterIndscrbf1chFieldInlinkdscrbf1Shift)
}

// RegisterInwightchType Weight register of Rx channel 0
type RegisterInwightchType uint32

func (r *RegisterInwightchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInwightchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInwightchType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInwightchType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInwightchType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInwightchFieldRxweightShift = 8
	RegisterInwightchFieldRxweightMask  = 0xf00
)

// GetRxweight The weight of Rx channel 0.
func (r *RegisterInwightchType) GetRxweight() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInwightchFieldRxweightMask) >> RegisterInwightchFieldRxweightShift)
}

// SetRxweight The weight of Rx channel 0.
func (r *RegisterInwightchType) SetRxweight(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInwightchFieldRxweightMask)|(uint32(value)<<RegisterInwightchFieldRxweightShift))
}

// RegisterInprichType Priority register of Rx channel 0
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

// RegisterInperiselchType Peripheral selection of Rx channel 0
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

// GetPeriinsel This register is used to select peripheral for Rx channel 0. 0:SPI2. 1: SPI3. 2: UHCI0. 3: I2S0. 4: I2S1. 5: LCD_CAM. 6: AES. 7: SHA. 8: ADC_DAC. 9: RMT.
func (r *RegisterInperiselchType) GetPeriinsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInperiselchFieldPeriinselMask) >> RegisterInperiselchFieldPeriinselShift)
}

// SetPeriinsel This register is used to select peripheral for Rx channel 0. 0:SPI2. 1: SPI3. 2: UHCI0. 3: I2S0. 4: I2S1. 5: LCD_CAM. 6: AES. 7: SHA. 8: ADC_DAC. 9: RMT.
func (r *RegisterInperiselchType) SetPeriinsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInperiselchFieldPeriinselMask)|(uint32(value)<<RegisterInperiselchFieldPeriinselShift))
}

// RegisterOutconf0chType Configure 0 register of Tx channel 0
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

// RegisterOutconf1chType Configure 1 register of Tx channel 0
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

const (
	RegisterOutconf1chFieldOutextmembksizeShift = 13
	RegisterOutconf1chFieldOutextmembksizeMask  = 0x6000
)

// GetOutextmembksize Block size of Tx channel 0 when DMA access external SRAM. 0: 16 bytes 1: 32 bytes 2/3:reserved
func (r *RegisterOutconf1chType) GetOutextmembksize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutconf1chFieldOutextmembksizeMask) >> RegisterOutconf1chFieldOutextmembksizeShift)
}

// SetOutextmembksize Block size of Tx channel 0 when DMA access external SRAM. 0: 16 bytes 1: 32 bytes 2/3:reserved
func (r *RegisterOutconf1chType) SetOutextmembksize(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutconf1chFieldOutextmembksizeMask)|(uint32(value)<<RegisterOutconf1chFieldOutextmembksizeShift))
}

// RegisterOutintrawchType Raw status interrupt of Tx channel 0
type RegisterOutintrawchType uint32

func (r *RegisterOutintrawchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutintrawchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutintrawchType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutintrawchType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutintrawchType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutintrawchFieldOutdoneShift = 0
	RegisterOutintrawchFieldOutdoneMask  = 0x1
)

// GetOutdone The raw interrupt bit turns to high level when the last data pointed by one outlink descriptor has been transmitted to peripherals for Tx channel 0.
func (r *RegisterOutintrawchType) GetOutdone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutintrawchFieldOutdoneMask) != 0
}

// SetOutdone The raw interrupt bit turns to high level when the last data pointed by one outlink descriptor has been transmitted to peripherals for Tx channel 0.
func (r *RegisterOutintrawchType) SetOutdone(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutintrawchFieldOutdoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutintrawchFieldOutdoneMask)
	}
}

const (
	RegisterOutintrawchFieldOuteofShift = 1
	RegisterOutintrawchFieldOuteofMask  = 0x2
)

// GetOuteof The raw interrupt bit turns to high level when the last data pointed by one outlink descriptor has been read from memory for Tx channel 0.
func (r *RegisterOutintrawchType) GetOuteof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutintrawchFieldOuteofMask) != 0
}

// SetOuteof The raw interrupt bit turns to high level when the last data pointed by one outlink descriptor has been read from memory for Tx channel 0.
func (r *RegisterOutintrawchType) SetOuteof(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutintrawchFieldOuteofMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutintrawchFieldOuteofMask)
	}
}

const (
	RegisterOutintrawchFieldOutdscrerrShift = 2
	RegisterOutintrawchFieldOutdscrerrMask  = 0x4
)

// GetOutdscrerr The raw interrupt bit turns to high level when detecting outlink descriptor error, including owner error, the second and third word error of outlink descriptor for Tx channel 0.
func (r *RegisterOutintrawchType) GetOutdscrerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutintrawchFieldOutdscrerrMask) != 0
}

// SetOutdscrerr The raw interrupt bit turns to high level when detecting outlink descriptor error, including owner error, the second and third word error of outlink descriptor for Tx channel 0.
func (r *RegisterOutintrawchType) SetOutdscrerr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutintrawchFieldOutdscrerrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutintrawchFieldOutdscrerrMask)
	}
}

const (
	RegisterOutintrawchFieldOuttotaleofShift = 3
	RegisterOutintrawchFieldOuttotaleofMask  = 0x8
)

// GetOuttotaleof The raw interrupt bit turns to high level when data corresponding a outlink (includes one link descriptor or few link descriptors) is transmitted out for Tx channel 0.
func (r *RegisterOutintrawchType) GetOuttotaleof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutintrawchFieldOuttotaleofMask) != 0
}

// SetOuttotaleof The raw interrupt bit turns to high level when data corresponding a outlink (includes one link descriptor or few link descriptors) is transmitted out for Tx channel 0.
func (r *RegisterOutintrawchType) SetOuttotaleof(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutintrawchFieldOuttotaleofMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutintrawchFieldOuttotaleofMask)
	}
}

const (
	RegisterOutintrawchFieldOutfifoovfl1Shift = 4
	RegisterOutintrawchFieldOutfifoovfl1Mask  = 0x10
)

// GetOutfifoovfl1 This raw interrupt bit turns to high level when level 1 fifo of Tx channel 0 is overflow.
func (r *RegisterOutintrawchType) GetOutfifoovfl1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutintrawchFieldOutfifoovfl1Mask) != 0
}

// SetOutfifoovfl1 This raw interrupt bit turns to high level when level 1 fifo of Tx channel 0 is overflow.
func (r *RegisterOutintrawchType) SetOutfifoovfl1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutintrawchFieldOutfifoovfl1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutintrawchFieldOutfifoovfl1Mask)
	}
}

const (
	RegisterOutintrawchFieldOutfifoudfl1Shift = 5
	RegisterOutintrawchFieldOutfifoudfl1Mask  = 0x20
)

// GetOutfifoudfl1 This raw interrupt bit turns to high level when level 1 fifo of Tx channel 0 is underflow.
func (r *RegisterOutintrawchType) GetOutfifoudfl1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutintrawchFieldOutfifoudfl1Mask) != 0
}

// SetOutfifoudfl1 This raw interrupt bit turns to high level when level 1 fifo of Tx channel 0 is underflow.
func (r *RegisterOutintrawchType) SetOutfifoudfl1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutintrawchFieldOutfifoudfl1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutintrawchFieldOutfifoudfl1Mask)
	}
}

const (
	RegisterOutintrawchFieldOutfifoovfl3Shift = 6
	RegisterOutintrawchFieldOutfifoovfl3Mask  = 0x40
)

// GetOutfifoovfl3 This raw interrupt bit turns to high level when level 3 fifo of Tx channel 0 is overflow.
func (r *RegisterOutintrawchType) GetOutfifoovfl3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutintrawchFieldOutfifoovfl3Mask) != 0
}

// SetOutfifoovfl3 This raw interrupt bit turns to high level when level 3 fifo of Tx channel 0 is overflow.
func (r *RegisterOutintrawchType) SetOutfifoovfl3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutintrawchFieldOutfifoovfl3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutintrawchFieldOutfifoovfl3Mask)
	}
}

const (
	RegisterOutintrawchFieldOutfifoudfl3Shift = 7
	RegisterOutintrawchFieldOutfifoudfl3Mask  = 0x80
)

// GetOutfifoudfl3 This raw interrupt bit turns to high level when level 3 fifo of Tx channel 0 is underflow.
func (r *RegisterOutintrawchType) GetOutfifoudfl3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutintrawchFieldOutfifoudfl3Mask) != 0
}

// SetOutfifoudfl3 This raw interrupt bit turns to high level when level 3 fifo of Tx channel 0 is underflow.
func (r *RegisterOutintrawchType) SetOutfifoudfl3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutintrawchFieldOutfifoudfl3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutintrawchFieldOutfifoudfl3Mask)
	}
}

// RegisterOutintstchType Masked interrupt of Tx channel 0
type RegisterOutintstchType uint32

func (r *RegisterOutintstchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutintstchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutintstchType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutintstchType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutintstchType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutintstchFieldOutdoneShift = 0
	RegisterOutintstchFieldOutdoneMask  = 0x1
)

// GetOutdone The raw interrupt status bit for the OUT_DONE_CH_INT interrupt.
func (r *RegisterOutintstchType) GetOutdone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutintstchFieldOutdoneMask) != 0
}

const (
	RegisterOutintstchFieldOuteofShift = 1
	RegisterOutintstchFieldOuteofMask  = 0x2
)

// GetOuteof The raw interrupt status bit for the OUT_EOF_CH_INT interrupt.
func (r *RegisterOutintstchType) GetOuteof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutintstchFieldOuteofMask) != 0
}

const (
	RegisterOutintstchFieldOutdscrerrShift = 2
	RegisterOutintstchFieldOutdscrerrMask  = 0x4
)

// GetOutdscrerr The raw interrupt status bit for the OUT_DSCR_ERR_CH_INT interrupt.
func (r *RegisterOutintstchType) GetOutdscrerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutintstchFieldOutdscrerrMask) != 0
}

const (
	RegisterOutintstchFieldOuttotaleofShift = 3
	RegisterOutintstchFieldOuttotaleofMask  = 0x8
)

// GetOuttotaleof The raw interrupt status bit for the OUT_TOTAL_EOF_CH_INT interrupt.
func (r *RegisterOutintstchType) GetOuttotaleof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutintstchFieldOuttotaleofMask) != 0
}

const (
	RegisterOutintstchFieldOutfifoovfl1Shift = 4
	RegisterOutintstchFieldOutfifoovfl1Mask  = 0x10
)

// GetOutfifoovfl1 The raw interrupt status bit for the OUTFIFO_OVF_L1_CH_INT interrupt.
func (r *RegisterOutintstchType) GetOutfifoovfl1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutintstchFieldOutfifoovfl1Mask) != 0
}

const (
	RegisterOutintstchFieldOutfifoudfl1Shift = 5
	RegisterOutintstchFieldOutfifoudfl1Mask  = 0x20
)

// GetOutfifoudfl1 The raw interrupt status bit for the OUTFIFO_UDF_L1_CH_INT interrupt.
func (r *RegisterOutintstchType) GetOutfifoudfl1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutintstchFieldOutfifoudfl1Mask) != 0
}

const (
	RegisterOutintstchFieldOutfifoovfl3Shift = 6
	RegisterOutintstchFieldOutfifoovfl3Mask  = 0x40
)

// GetOutfifoovfl3 The raw interrupt status bit for the OUTFIFO_OVF_L3_CH_INT interrupt.
func (r *RegisterOutintstchType) GetOutfifoovfl3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutintstchFieldOutfifoovfl3Mask) != 0
}

const (
	RegisterOutintstchFieldOutfifoudfl3Shift = 7
	RegisterOutintstchFieldOutfifoudfl3Mask  = 0x80
)

// GetOutfifoudfl3 The raw interrupt status bit for the OUTFIFO_UDF_L3_CH_INT interrupt.
func (r *RegisterOutintstchType) GetOutfifoudfl3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutintstchFieldOutfifoudfl3Mask) != 0
}

// RegisterOutintenachType Interrupt enable bits of Tx channel 0
type RegisterOutintenachType uint32

func (r *RegisterOutintenachType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutintenachType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutintenachType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutintenachType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutintenachType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutintenachFieldOutdoneShift = 0
	RegisterOutintenachFieldOutdoneMask  = 0x1
)

// GetOutdone The interrupt enable bit for the OUT_DONE_CH_INT interrupt.
func (r *RegisterOutintenachType) GetOutdone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutintenachFieldOutdoneMask) != 0
}

// SetOutdone The interrupt enable bit for the OUT_DONE_CH_INT interrupt.
func (r *RegisterOutintenachType) SetOutdone(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutintenachFieldOutdoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutintenachFieldOutdoneMask)
	}
}

const (
	RegisterOutintenachFieldOuteofShift = 1
	RegisterOutintenachFieldOuteofMask  = 0x2
)

// GetOuteof The interrupt enable bit for the OUT_EOF_CH_INT interrupt.
func (r *RegisterOutintenachType) GetOuteof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutintenachFieldOuteofMask) != 0
}

// SetOuteof The interrupt enable bit for the OUT_EOF_CH_INT interrupt.
func (r *RegisterOutintenachType) SetOuteof(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutintenachFieldOuteofMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutintenachFieldOuteofMask)
	}
}

const (
	RegisterOutintenachFieldOutdscrerrShift = 2
	RegisterOutintenachFieldOutdscrerrMask  = 0x4
)

// GetOutdscrerr The interrupt enable bit for the OUT_DSCR_ERR_CH_INT interrupt.
func (r *RegisterOutintenachType) GetOutdscrerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutintenachFieldOutdscrerrMask) != 0
}

// SetOutdscrerr The interrupt enable bit for the OUT_DSCR_ERR_CH_INT interrupt.
func (r *RegisterOutintenachType) SetOutdscrerr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutintenachFieldOutdscrerrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutintenachFieldOutdscrerrMask)
	}
}

const (
	RegisterOutintenachFieldOuttotaleofShift = 3
	RegisterOutintenachFieldOuttotaleofMask  = 0x8
)

// GetOuttotaleof The interrupt enable bit for the OUT_TOTAL_EOF_CH_INT interrupt.
func (r *RegisterOutintenachType) GetOuttotaleof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutintenachFieldOuttotaleofMask) != 0
}

// SetOuttotaleof The interrupt enable bit for the OUT_TOTAL_EOF_CH_INT interrupt.
func (r *RegisterOutintenachType) SetOuttotaleof(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutintenachFieldOuttotaleofMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutintenachFieldOuttotaleofMask)
	}
}

const (
	RegisterOutintenachFieldOutfifoovfl1Shift = 4
	RegisterOutintenachFieldOutfifoovfl1Mask  = 0x10
)

// GetOutfifoovfl1 The interrupt enable bit for the OUTFIFO_OVF_L1_CH_INT interrupt.
func (r *RegisterOutintenachType) GetOutfifoovfl1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutintenachFieldOutfifoovfl1Mask) != 0
}

// SetOutfifoovfl1 The interrupt enable bit for the OUTFIFO_OVF_L1_CH_INT interrupt.
func (r *RegisterOutintenachType) SetOutfifoovfl1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutintenachFieldOutfifoovfl1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutintenachFieldOutfifoovfl1Mask)
	}
}

const (
	RegisterOutintenachFieldOutfifoudfl1Shift = 5
	RegisterOutintenachFieldOutfifoudfl1Mask  = 0x20
)

// GetOutfifoudfl1 The interrupt enable bit for the OUTFIFO_UDF_L1_CH_INT interrupt.
func (r *RegisterOutintenachType) GetOutfifoudfl1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutintenachFieldOutfifoudfl1Mask) != 0
}

// SetOutfifoudfl1 The interrupt enable bit for the OUTFIFO_UDF_L1_CH_INT interrupt.
func (r *RegisterOutintenachType) SetOutfifoudfl1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutintenachFieldOutfifoudfl1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutintenachFieldOutfifoudfl1Mask)
	}
}

const (
	RegisterOutintenachFieldOutfifoovfl3Shift = 6
	RegisterOutintenachFieldOutfifoovfl3Mask  = 0x40
)

// GetOutfifoovfl3 The interrupt enable bit for the OUTFIFO_OVF_L3_CH_INT interrupt.
func (r *RegisterOutintenachType) GetOutfifoovfl3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutintenachFieldOutfifoovfl3Mask) != 0
}

// SetOutfifoovfl3 The interrupt enable bit for the OUTFIFO_OVF_L3_CH_INT interrupt.
func (r *RegisterOutintenachType) SetOutfifoovfl3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutintenachFieldOutfifoovfl3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutintenachFieldOutfifoovfl3Mask)
	}
}

const (
	RegisterOutintenachFieldOutfifoudfl3Shift = 7
	RegisterOutintenachFieldOutfifoudfl3Mask  = 0x80
)

// GetOutfifoudfl3 The interrupt enable bit for the OUTFIFO_UDF_L3_CH_INT interrupt.
func (r *RegisterOutintenachType) GetOutfifoudfl3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutintenachFieldOutfifoudfl3Mask) != 0
}

// SetOutfifoudfl3 The interrupt enable bit for the OUTFIFO_UDF_L3_CH_INT interrupt.
func (r *RegisterOutintenachType) SetOutfifoudfl3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutintenachFieldOutfifoudfl3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutintenachFieldOutfifoudfl3Mask)
	}
}

// RegisterOutintclrchType Interrupt clear bits of Tx channel 0
type RegisterOutintclrchType uint32

func (r *RegisterOutintclrchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutintclrchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutintclrchType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutintclrchType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutintclrchType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutintclrchFieldOutdoneShift = 0
	RegisterOutintclrchFieldOutdoneMask  = 0x1
)

// SetOutdone Set this bit to clear the OUT_DONE_CH_INT interrupt.
func (r *RegisterOutintclrchType) SetOutdone(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutintclrchFieldOutdoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutintclrchFieldOutdoneMask)
	}
}

const (
	RegisterOutintclrchFieldOuteofShift = 1
	RegisterOutintclrchFieldOuteofMask  = 0x2
)

// SetOuteof Set this bit to clear the OUT_EOF_CH_INT interrupt.
func (r *RegisterOutintclrchType) SetOuteof(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutintclrchFieldOuteofMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutintclrchFieldOuteofMask)
	}
}

const (
	RegisterOutintclrchFieldOutdscrerrShift = 2
	RegisterOutintclrchFieldOutdscrerrMask  = 0x4
)

// SetOutdscrerr Set this bit to clear the OUT_DSCR_ERR_CH_INT interrupt.
func (r *RegisterOutintclrchType) SetOutdscrerr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutintclrchFieldOutdscrerrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutintclrchFieldOutdscrerrMask)
	}
}

const (
	RegisterOutintclrchFieldOuttotaleofShift = 3
	RegisterOutintclrchFieldOuttotaleofMask  = 0x8
)

// SetOuttotaleof Set this bit to clear the OUT_TOTAL_EOF_CH_INT interrupt.
func (r *RegisterOutintclrchType) SetOuttotaleof(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutintclrchFieldOuttotaleofMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutintclrchFieldOuttotaleofMask)
	}
}

const (
	RegisterOutintclrchFieldOutfifoovfl1Shift = 4
	RegisterOutintclrchFieldOutfifoovfl1Mask  = 0x10
)

// SetOutfifoovfl1 Set this bit to clear the OUTFIFO_OVF_L1_CH_INT interrupt.
func (r *RegisterOutintclrchType) SetOutfifoovfl1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutintclrchFieldOutfifoovfl1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutintclrchFieldOutfifoovfl1Mask)
	}
}

const (
	RegisterOutintclrchFieldOutfifoudfl1Shift = 5
	RegisterOutintclrchFieldOutfifoudfl1Mask  = 0x20
)

// SetOutfifoudfl1 Set this bit to clear the OUTFIFO_UDF_L1_CH_INT interrupt.
func (r *RegisterOutintclrchType) SetOutfifoudfl1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutintclrchFieldOutfifoudfl1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutintclrchFieldOutfifoudfl1Mask)
	}
}

const (
	RegisterOutintclrchFieldOutfifoovfl3Shift = 6
	RegisterOutintclrchFieldOutfifoovfl3Mask  = 0x40
)

// SetOutfifoovfl3 Set this bit to clear the OUTFIFO_OVF_L3_CH_INT interrupt.
func (r *RegisterOutintclrchType) SetOutfifoovfl3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutintclrchFieldOutfifoovfl3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutintclrchFieldOutfifoovfl3Mask)
	}
}

const (
	RegisterOutintclrchFieldOutfifoudfl3Shift = 7
	RegisterOutintclrchFieldOutfifoudfl3Mask  = 0x80
)

// SetOutfifoudfl3 Set this bit to clear the OUTFIFO_UDF_L3_CH_INT interrupt.
func (r *RegisterOutintclrchType) SetOutfifoudfl3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutintclrchFieldOutfifoudfl3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutintclrchFieldOutfifoudfl3Mask)
	}
}

// RegisterOutfifostatuschType Transmit FIFO status of Tx channel 0
type RegisterOutfifostatuschType uint32

func (r *RegisterOutfifostatuschType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutfifostatuschType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutfifostatuschType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutfifostatuschType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutfifostatuschType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutfifostatuschFieldOutfifofulll1Shift = 0
	RegisterOutfifostatuschFieldOutfifofulll1Mask  = 0x1
)

// GetOutfifofulll1 L1 Tx FIFO full signal for Tx channel 0.
func (r *RegisterOutfifostatuschType) GetOutfifofulll1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutfifostatuschFieldOutfifofulll1Mask) != 0
}

const (
	RegisterOutfifostatuschFieldOutfifoemptyl1Shift = 1
	RegisterOutfifostatuschFieldOutfifoemptyl1Mask  = 0x2
)

// GetOutfifoemptyl1 L1 Tx FIFO empty signal for Tx channel 0.
func (r *RegisterOutfifostatuschType) GetOutfifoemptyl1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutfifostatuschFieldOutfifoemptyl1Mask) != 0
}

const (
	RegisterOutfifostatuschFieldOutfifofulll2Shift = 2
	RegisterOutfifostatuschFieldOutfifofulll2Mask  = 0x4
)

// GetOutfifofulll2 L2 Tx FIFO full signal for Tx channel 0.
func (r *RegisterOutfifostatuschType) GetOutfifofulll2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutfifostatuschFieldOutfifofulll2Mask) != 0
}

const (
	RegisterOutfifostatuschFieldOutfifoemptyl2Shift = 3
	RegisterOutfifostatuschFieldOutfifoemptyl2Mask  = 0x8
)

// GetOutfifoemptyl2 L2 Tx FIFO empty signal for Tx channel 0.
func (r *RegisterOutfifostatuschType) GetOutfifoemptyl2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutfifostatuschFieldOutfifoemptyl2Mask) != 0
}

const (
	RegisterOutfifostatuschFieldOutfifofulll3Shift = 4
	RegisterOutfifostatuschFieldOutfifofulll3Mask  = 0x10
)

// GetOutfifofulll3 L3 Tx FIFO full signal for Tx channel 0.
func (r *RegisterOutfifostatuschType) GetOutfifofulll3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutfifostatuschFieldOutfifofulll3Mask) != 0
}

const (
	RegisterOutfifostatuschFieldOutfifoemptyl3Shift = 5
	RegisterOutfifostatuschFieldOutfifoemptyl3Mask  = 0x20
)

// GetOutfifoemptyl3 L3 Tx FIFO empty signal for Tx channel 0.
func (r *RegisterOutfifostatuschType) GetOutfifoemptyl3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutfifostatuschFieldOutfifoemptyl3Mask) != 0
}

const (
	RegisterOutfifostatuschFieldOutfifocntl1Shift = 6
	RegisterOutfifostatuschFieldOutfifocntl1Mask  = 0x7c0
)

// GetOutfifocntl1 The register stores the byte number of the data in L1 Tx FIFO for Tx channel 0.
func (r *RegisterOutfifostatuschType) GetOutfifocntl1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutfifostatuschFieldOutfifocntl1Mask) >> RegisterOutfifostatuschFieldOutfifocntl1Shift)
}

const (
	RegisterOutfifostatuschFieldOutfifocntl2Shift = 11
	RegisterOutfifostatuschFieldOutfifocntl2Mask  = 0x3f800
)

// GetOutfifocntl2 The register stores the byte number of the data in L2 Tx FIFO for Tx channel 0.
func (r *RegisterOutfifostatuschType) GetOutfifocntl2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutfifostatuschFieldOutfifocntl2Mask) >> RegisterOutfifostatuschFieldOutfifocntl2Shift)
}

const (
	RegisterOutfifostatuschFieldOutfifocntl3Shift = 18
	RegisterOutfifostatuschFieldOutfifocntl3Mask  = 0x7c0000
)

// GetOutfifocntl3 The register stores the byte number of the data in L3 Tx FIFO for Tx channel 0.
func (r *RegisterOutfifostatuschType) GetOutfifocntl3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutfifostatuschFieldOutfifocntl3Mask) >> RegisterOutfifostatuschFieldOutfifocntl3Shift)
}

const (
	RegisterOutfifostatuschFieldOutremainunder1bl3Shift = 23
	RegisterOutfifostatuschFieldOutremainunder1bl3Mask  = 0x800000
)

// GetOutremainunder1bl3 reserved
func (r *RegisterOutfifostatuschType) GetOutremainunder1bl3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutfifostatuschFieldOutremainunder1bl3Mask) != 0
}

const (
	RegisterOutfifostatuschFieldOutremainunder2bl3Shift = 24
	RegisterOutfifostatuschFieldOutremainunder2bl3Mask  = 0x1000000
)

// GetOutremainunder2bl3 reserved
func (r *RegisterOutfifostatuschType) GetOutremainunder2bl3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutfifostatuschFieldOutremainunder2bl3Mask) != 0
}

const (
	RegisterOutfifostatuschFieldOutremainunder3bl3Shift = 25
	RegisterOutfifostatuschFieldOutremainunder3bl3Mask  = 0x2000000
)

// GetOutremainunder3bl3 reserved
func (r *RegisterOutfifostatuschType) GetOutremainunder3bl3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutfifostatuschFieldOutremainunder3bl3Mask) != 0
}

const (
	RegisterOutfifostatuschFieldOutremainunder4bl3Shift = 26
	RegisterOutfifostatuschFieldOutremainunder4bl3Mask  = 0x4000000
)

// GetOutremainunder4bl3 reserved
func (r *RegisterOutfifostatuschType) GetOutremainunder4bl3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutfifostatuschFieldOutremainunder4bl3Mask) != 0
}

// RegisterOutpushchType Push control register of Rx channel 0
type RegisterOutpushchType uint32

func (r *RegisterOutpushchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutpushchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutpushchType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutpushchType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutpushchType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutpushchFieldOutfifowdataShift = 0
	RegisterOutpushchFieldOutfifowdataMask  = 0x1ff
)

// GetOutfifowdata This register stores the data that need to be pushed into DMA FIFO.
func (r *RegisterOutpushchType) GetOutfifowdata() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOutpushchFieldOutfifowdataMask) >> RegisterOutpushchFieldOutfifowdataShift)
}

// SetOutfifowdata This register stores the data that need to be pushed into DMA FIFO.
func (r *RegisterOutpushchType) SetOutfifowdata(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutpushchFieldOutfifowdataMask)|(uint32(value)<<RegisterOutpushchFieldOutfifowdataShift))
}

const (
	RegisterOutpushchFieldOutfifopushShift = 9
	RegisterOutpushchFieldOutfifopushMask  = 0x200
)

// GetOutfifopush Set this bit to push data into DMA FIFO.
func (r *RegisterOutpushchType) GetOutfifopush() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutpushchFieldOutfifopushMask) != 0
}

// SetOutfifopush Set this bit to push data into DMA FIFO.
func (r *RegisterOutpushchType) SetOutfifopush(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutpushchFieldOutfifopushMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutpushchFieldOutfifopushMask)
	}
}

// RegisterOutlinkchType Link descriptor configure and control register of Tx channel 0
type RegisterOutlinkchType uint32

func (r *RegisterOutlinkchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutlinkchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutlinkchType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutlinkchType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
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
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutlinkchFieldOutlinkaddrMask)|(uint32(value)<<RegisterOutlinkchFieldOutlinkaddrShift))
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
func (r *RegisterOutlinkchType) SetOutlinkstop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutlinkchFieldOutlinkstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutlinkchFieldOutlinkstopMask)
	}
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
func (r *RegisterOutlinkchType) SetOutlinkstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutlinkchFieldOutlinkstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutlinkchFieldOutlinkstartMask)
	}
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
func (r *RegisterOutlinkchType) SetOutlinkrestart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutlinkchFieldOutlinkrestartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutlinkchFieldOutlinkrestartMask)
	}
}

const (
	RegisterOutlinkchFieldOutlinkparkShift = 23
	RegisterOutlinkchFieldOutlinkparkMask  = 0x800000
)

// GetOutlinkpark 1: the outlink descriptor's FSM is in idle state. 0: the outlink descriptor's FSM is working.
func (r *RegisterOutlinkchType) GetOutlinkpark() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutlinkchFieldOutlinkparkMask) != 0
}

// RegisterOutstatechType Transmit status of Tx channel 0
type RegisterOutstatechType uint32

func (r *RegisterOutstatechType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutstatechType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutstatechType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutstatechType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutstatechType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutstatechFieldOutlinkdscraddrShift = 0
	RegisterOutstatechFieldOutlinkdscraddrMask  = 0x3ffff
)

// GetOutlinkdscraddr This register stores the current outlink descriptor's address.
func (r *RegisterOutstatechType) GetOutlinkdscraddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutstatechFieldOutlinkdscraddrMask) >> RegisterOutstatechFieldOutlinkdscraddrShift)
}

const (
	RegisterOutstatechFieldOutdscrstateShift = 18
	RegisterOutstatechFieldOutdscrstateMask  = 0xc0000
)

// GetOutdscrstate reserved
func (r *RegisterOutstatechType) GetOutdscrstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutstatechFieldOutdscrstateMask) >> RegisterOutstatechFieldOutdscrstateShift)
}

const (
	RegisterOutstatechFieldOutstateShift = 20
	RegisterOutstatechFieldOutstateMask  = 0x700000
)

// GetOutstate reserved
func (r *RegisterOutstatechType) GetOutstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutstatechFieldOutstateMask) >> RegisterOutstatechFieldOutstateShift)
}

// RegisterOuteofdesaddrchType Outlink descriptor address when EOF occurs of Tx channel 0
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

// RegisterOuteofbfrdesaddrchType The last outlink descriptor address when EOF occurs of Tx channel 0
type RegisterOuteofbfrdesaddrchType uint32

func (r *RegisterOuteofbfrdesaddrchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOuteofbfrdesaddrchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOuteofbfrdesaddrchType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOuteofbfrdesaddrchType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOuteofbfrdesaddrchType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOuteofbfrdesaddrchFieldOuteofbfrdesaddrShift = 0
	RegisterOuteofbfrdesaddrchFieldOuteofbfrdesaddrMask  = 0xffffffff
)

// GetOuteofbfrdesaddr This register stores the address of the outlink descriptor before the last outlink descriptor.
func (r *RegisterOuteofbfrdesaddrchType) GetOuteofbfrdesaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOuteofbfrdesaddrchFieldOuteofbfrdesaddrMask) >> RegisterOuteofbfrdesaddrchFieldOuteofbfrdesaddrShift)
}

// RegisterOutdscrchType Current inlink descriptor address of Tx channel 0
type RegisterOutdscrchType uint32

func (r *RegisterOutdscrchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutdscrchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutdscrchType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutdscrchType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutdscrchType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutdscrchFieldOutlinkdscrShift = 0
	RegisterOutdscrchFieldOutlinkdscrMask  = 0xffffffff
)

// GetOutlinkdscr The address of the current outlink descriptor y.
func (r *RegisterOutdscrchType) GetOutlinkdscr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutdscrchFieldOutlinkdscrMask) >> RegisterOutdscrchFieldOutlinkdscrShift)
}

// RegisterOutdscrbf0chType The last inlink descriptor address of Tx channel 0
type RegisterOutdscrbf0chType uint32

func (r *RegisterOutdscrbf0chType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutdscrbf0chType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutdscrbf0chType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutdscrbf0chType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutdscrbf0chType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutdscrbf0chFieldOutlinkdscrbf0Shift = 0
	RegisterOutdscrbf0chFieldOutlinkdscrbf0Mask  = 0xffffffff
)

// GetOutlinkdscrbf0 The address of the last outlink descriptor y-1.
func (r *RegisterOutdscrbf0chType) GetOutlinkdscrbf0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutdscrbf0chFieldOutlinkdscrbf0Mask) >> RegisterOutdscrbf0chFieldOutlinkdscrbf0Shift)
}

// RegisterOutdscrbf1chType The second-to-last inlink descriptor address of Tx channel 0
type RegisterOutdscrbf1chType uint32

func (r *RegisterOutdscrbf1chType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutdscrbf1chType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutdscrbf1chType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutdscrbf1chType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutdscrbf1chType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutdscrbf1chFieldOutlinkdscrbf1Shift = 0
	RegisterOutdscrbf1chFieldOutlinkdscrbf1Mask  = 0xffffffff
)

// GetOutlinkdscrbf1 The address of the second-to-last inlink descriptor x-2.
func (r *RegisterOutdscrbf1chType) GetOutlinkdscrbf1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutdscrbf1chFieldOutlinkdscrbf1Mask) >> RegisterOutdscrbf1chFieldOutlinkdscrbf1Shift)
}

// RegisterOutwightchType Weight register of Rx channel 0
type RegisterOutwightchType uint32

func (r *RegisterOutwightchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutwightchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutwightchType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutwightchType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutwightchType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutwightchFieldTxweightShift = 8
	RegisterOutwightchFieldTxweightMask  = 0xf00
)

// GetTxweight The weight of Tx channel 0.
func (r *RegisterOutwightchType) GetTxweight() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutwightchFieldTxweightMask) >> RegisterOutwightchFieldTxweightShift)
}

// SetTxweight The weight of Tx channel 0.
func (r *RegisterOutwightchType) SetTxweight(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutwightchFieldTxweightMask)|(uint32(value)<<RegisterOutwightchFieldTxweightShift))
}

// RegisterOutprichType Priority register of Tx channel 0.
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

// RegisterOutperiselchType Peripheral selection of Tx channel 0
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

// GetPerioutsel This register is used to select peripheral for Tx channel 0. 0:SPI2. 1: SPI3. 2: UHCI0. 3: I2S0. 4: I2S1. 5: LCD_CAM. 6: AES. 7: SHA. 8: ADC_DAC. 9: RMT.
func (r *RegisterOutperiselchType) GetPerioutsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutperiselchFieldPerioutselMask) >> RegisterOutperiselchFieldPerioutselShift)
}

// SetPerioutsel This register is used to select peripheral for Tx channel 0. 0:SPI2. 1: SPI3. 2: UHCI0. 3: I2S0. 4: I2S1. 5: LCD_CAM. 6: AES. 7: SHA. 8: ADC_DAC. 9: RMT.
func (r *RegisterOutperiselchType) SetPerioutsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutperiselchFieldPerioutselMask)|(uint32(value)<<RegisterOutperiselchFieldPerioutselShift))
}

// RegisterAhbtestType reserved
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

// RegisterPdconfType reserved
type RegisterPdconfType uint32

func (r *RegisterPdconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPdconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPdconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPdconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPdconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPdconfFieldDmaramforcepdShift = 4
	RegisterPdconfFieldDmaramforcepdMask  = 0x10
)

// GetDmaramforcepd Set this bit to force power down DMA internal memory.
func (r *RegisterPdconfType) GetDmaramforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPdconfFieldDmaramforcepdMask) != 0
}

// SetDmaramforcepd Set this bit to force power down DMA internal memory.
func (r *RegisterPdconfType) SetDmaramforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPdconfFieldDmaramforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPdconfFieldDmaramforcepdMask)
	}
}

const (
	RegisterPdconfFieldDmaramforcepuShift = 5
	RegisterPdconfFieldDmaramforcepuMask  = 0x20
)

// GetDmaramforcepu Set this bit to force power up DMA internal memory
func (r *RegisterPdconfType) GetDmaramforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPdconfFieldDmaramforcepuMask) != 0
}

// SetDmaramforcepu Set this bit to force power up DMA internal memory
func (r *RegisterPdconfType) SetDmaramforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPdconfFieldDmaramforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPdconfFieldDmaramforcepuMask)
	}
}

const (
	RegisterPdconfFieldDmaramclkfoShift = 6
	RegisterPdconfFieldDmaramclkfoMask  = 0x40
)

// GetDmaramclkfo 1: Force to open the clock and bypass the gate-clock when accessing the RAM in DMA. 0: A gate-clock will be used when accessing the RAM in DMA.
func (r *RegisterPdconfType) GetDmaramclkfo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPdconfFieldDmaramclkfoMask) != 0
}

// SetDmaramclkfo 1: Force to open the clock and bypass the gate-clock when accessing the RAM in DMA. 0: A gate-clock will be used when accessing the RAM in DMA.
func (r *RegisterPdconfType) SetDmaramclkfo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPdconfFieldDmaramclkfoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPdconfFieldDmaramclkfoMask)
	}
}

// RegisterMiscconfType MISC register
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
	RegisterMiscconfFieldAhbmrstexterShift = 1
	RegisterMiscconfFieldAhbmrstexterMask  = 0x2
)

// GetAhbmrstexter Set this bit, then clear this bit to reset the external ahb FSM.
func (r *RegisterMiscconfType) GetAhbmrstexter() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscconfFieldAhbmrstexterMask) != 0
}

// SetAhbmrstexter Set this bit, then clear this bit to reset the external ahb FSM.
func (r *RegisterMiscconfType) SetAhbmrstexter(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMiscconfFieldAhbmrstexterMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMiscconfFieldAhbmrstexterMask)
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
	RegisterMiscconfFieldClkenShift = 4
	RegisterMiscconfFieldClkenMask  = 0x10
)

// GetClken 1'h1: Force clock on for register. 1'h0: Support clock only when application writes registers.
func (r *RegisterMiscconfType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMiscconfFieldClkenMask) != 0
}

// SetClken 1'h1: Force clock on for register. 1'h0: Support clock only when application writes registers.
func (r *RegisterMiscconfType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMiscconfFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMiscconfFieldClkenMask)
	}
}

// RegisterInsramsizechType Receive L2 FIFO depth of Rx channel 0
type RegisterInsramsizechType uint32

func (r *RegisterInsramsizechType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInsramsizechType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInsramsizechType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInsramsizechType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInsramsizechType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInsramsizechFieldInsizeShift = 0
	RegisterInsramsizechFieldInsizeMask  = 0x7f
)

// GetInsize This register is used to configure the size of L2 Tx FIFO for Rx channel 0. 0:16 bytes. 1:24 bytes. 2:32 bytes. 3: 40 bytes. 4: 48 bytes. 5:56 bytes. 6: 64 bytes. 7: 72 bytes. 8: 80 bytes.
func (r *RegisterInsramsizechType) GetInsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInsramsizechFieldInsizeMask) >> RegisterInsramsizechFieldInsizeShift)
}

// SetInsize This register is used to configure the size of L2 Tx FIFO for Rx channel 0. 0:16 bytes. 1:24 bytes. 2:32 bytes. 3: 40 bytes. 4: 48 bytes. 5:56 bytes. 6: 64 bytes. 7: 72 bytes. 8: 80 bytes.
func (r *RegisterInsramsizechType) SetInsize(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInsramsizechFieldInsizeMask)|(uint32(value)<<RegisterInsramsizechFieldInsizeShift))
}

// RegisterOutsramsizechType Transmit L2 FIFO depth of Tx channel 0
type RegisterOutsramsizechType uint32

func (r *RegisterOutsramsizechType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutsramsizechType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutsramsizechType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutsramsizechType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutsramsizechType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutsramsizechFieldOutsizeShift = 0
	RegisterOutsramsizechFieldOutsizeMask  = 0x7f
)

// GetOutsize This register is used to configure the size of L2 Tx FIFO for Tx channel 0. 0:16 bytes. 1:24 bytes. 2:32 bytes. 3: 40 bytes. 4: 48 bytes. 5:56 bytes. 6: 64 bytes. 7: 72 bytes. 8: 80 bytes.
func (r *RegisterOutsramsizechType) GetOutsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutsramsizechFieldOutsizeMask) >> RegisterOutsramsizechFieldOutsizeShift)
}

// SetOutsize This register is used to configure the size of L2 Tx FIFO for Tx channel 0. 0:16 bytes. 1:24 bytes. 2:32 bytes. 3: 40 bytes. 4: 48 bytes. 5:56 bytes. 6: 64 bytes. 7: 72 bytes. 8: 80 bytes.
func (r *RegisterOutsramsizechType) SetOutsize(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutsramsizechFieldOutsizeMask)|(uint32(value)<<RegisterOutsramsizechFieldOutsizeShift))
}

// RegisterExtmemrejectaddrType Reject address accessing external RAM
type RegisterExtmemrejectaddrType uint32

func (r *RegisterExtmemrejectaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterExtmemrejectaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterExtmemrejectaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterExtmemrejectaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterExtmemrejectaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterExtmemrejectaddrFieldExtmemrejectaddrShift = 0
	RegisterExtmemrejectaddrFieldExtmemrejectaddrMask  = 0xffffffff
)

// GetExtmemrejectaddr This register store the first address rejected by permission control when accessing external RAM.
func (r *RegisterExtmemrejectaddrType) GetExtmemrejectaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterExtmemrejectaddrFieldExtmemrejectaddrMask) >> RegisterExtmemrejectaddrFieldExtmemrejectaddrShift)
}

// RegisterExtmemrejectstType Reject status accessing external RAM
type RegisterExtmemrejectstType uint32

func (r *RegisterExtmemrejectstType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterExtmemrejectstType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterExtmemrejectstType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterExtmemrejectstType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterExtmemrejectstType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterExtmemrejectstFieldExtmemrejectatrrShift = 0
	RegisterExtmemrejectstFieldExtmemrejectatrrMask  = 0x3
)

// GetExtmemrejectatrr The reject accessing. Bit 0: if this bit is 1, the rejected accessing is READ. Bit 1: if this bit is 1, the rejected accessing is WRITE.
func (r *RegisterExtmemrejectstType) GetExtmemrejectatrr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterExtmemrejectstFieldExtmemrejectatrrMask) >> RegisterExtmemrejectstFieldExtmemrejectatrrShift)
}

const (
	RegisterExtmemrejectstFieldExtmemrejectchannelnumShift = 2
	RegisterExtmemrejectstFieldExtmemrejectchannelnumMask  = 0x3c
)

// GetExtmemrejectchannelnum The register indicate the reject accessing from which channel.
func (r *RegisterExtmemrejectstType) GetExtmemrejectchannelnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterExtmemrejectstFieldExtmemrejectchannelnumMask) >> RegisterExtmemrejectstFieldExtmemrejectchannelnumShift)
}

const (
	RegisterExtmemrejectstFieldExtmemrejectperinumShift = 6
	RegisterExtmemrejectstFieldExtmemrejectperinumMask  = 0xfc0
)

// GetExtmemrejectperinum This register indicate reject accessing from which peripheral.
func (r *RegisterExtmemrejectstType) GetExtmemrejectperinum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterExtmemrejectstFieldExtmemrejectperinumMask) >> RegisterExtmemrejectstFieldExtmemrejectperinumShift)
}

// RegisterExtmemrejectintrawType Raw interrupt status of external RAM permission
type RegisterExtmemrejectintrawType uint32

func (r *RegisterExtmemrejectintrawType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterExtmemrejectintrawType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterExtmemrejectintrawType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterExtmemrejectintrawType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterExtmemrejectintrawType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterExtmemrejectintrawFieldExtmemrejectintrawShift = 0
	RegisterExtmemrejectintrawFieldExtmemrejectintrawMask  = 0x1
)

// GetExtmemrejectintraw The raw interrupt bit turns to high level when accessing external RAM is rejected by permission control.
func (r *RegisterExtmemrejectintrawType) GetExtmemrejectintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtmemrejectintrawFieldExtmemrejectintrawMask) != 0
}

// SetExtmemrejectintraw The raw interrupt bit turns to high level when accessing external RAM is rejected by permission control.
func (r *RegisterExtmemrejectintrawType) SetExtmemrejectintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExtmemrejectintrawFieldExtmemrejectintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExtmemrejectintrawFieldExtmemrejectintrawMask)
	}
}

// RegisterExtmemrejectintstType Masked interrupt status of external RAM permission
type RegisterExtmemrejectintstType uint32

func (r *RegisterExtmemrejectintstType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterExtmemrejectintstType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterExtmemrejectintstType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterExtmemrejectintstType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterExtmemrejectintstType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterExtmemrejectintstFieldExtmemrejectintstShift = 0
	RegisterExtmemrejectintstFieldExtmemrejectintstMask  = 0x1
)

// GetExtmemrejectintst The raw interrupt status bit for the EXTMEM_REJECT_INT interrupt.
func (r *RegisterExtmemrejectintstType) GetExtmemrejectintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtmemrejectintstFieldExtmemrejectintstMask) != 0
}

// RegisterExtmemrejectintenaType Interrupt enable bits of external RAM permission
type RegisterExtmemrejectintenaType uint32

func (r *RegisterExtmemrejectintenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterExtmemrejectintenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterExtmemrejectintenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterExtmemrejectintenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterExtmemrejectintenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterExtmemrejectintenaFieldExtmemrejectintenaShift = 0
	RegisterExtmemrejectintenaFieldExtmemrejectintenaMask  = 0x1
)

// GetExtmemrejectintena The interrupt enable bit for the EXTMEM_REJECT_INT interrupt.
func (r *RegisterExtmemrejectintenaType) GetExtmemrejectintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtmemrejectintenaFieldExtmemrejectintenaMask) != 0
}

// SetExtmemrejectintena The interrupt enable bit for the EXTMEM_REJECT_INT interrupt.
func (r *RegisterExtmemrejectintenaType) SetExtmemrejectintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExtmemrejectintenaFieldExtmemrejectintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExtmemrejectintenaFieldExtmemrejectintenaMask)
	}
}

// RegisterExtmemrejectintclrType Interrupt clear bits of external RAM permission
type RegisterExtmemrejectintclrType uint32

func (r *RegisterExtmemrejectintclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterExtmemrejectintclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterExtmemrejectintclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterExtmemrejectintclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterExtmemrejectintclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterExtmemrejectintclrFieldExtmemrejectintclrShift = 0
	RegisterExtmemrejectintclrFieldExtmemrejectintclrMask  = 0x1
)

// SetExtmemrejectintclr Set this bit to clear the EXTMEM_REJECT_INT interrupt.
func (r *RegisterExtmemrejectintclrType) SetExtmemrejectintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExtmemrejectintclrFieldExtmemrejectintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExtmemrejectintclrFieldExtmemrejectintclrMask)
	}
}

// RegisterDateType Version control register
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
