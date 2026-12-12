//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && rp2040

package spi0

import (
	"unsafe"
	"volatile"
)

var (
	Spi0 = (*_spi0)(unsafe.Pointer(uintptr(0x4003c000)))
	Spi1 = (*_spi0)(unsafe.Pointer(uintptr(0x40040000)))

	Instances = [2]*_spi0{
		Spi0,
		Spi1,
	}
)

type _spi0 struct {
	Sspcr0       RegisterSspcr0Type
	Sspcr1       RegisterSspcr1Type
	Sspdr        RegisterSspdrType
	Sspsr        RegisterSspsrType
	Sspcpsr      RegisterSspcpsrType
	Sspimsc      RegisterSspimscType
	Sspris       RegisterSsprisType
	Sspmis       RegisterSspmisType
	Sspicr       RegisterSspicrType
	Sspdmacr     RegisterSspdmacrType
	_            [4024]byte
	Sspperiphid0 RegisterSspperiphid0Type
	Sspperiphid1 RegisterSspperiphid1Type
	Sspperiphid2 RegisterSspperiphid2Type
	Sspperiphid3 RegisterSspperiphid3Type
	Ssppcellid0  RegisterSsppcellid0Type
	Ssppcellid1  RegisterSsppcellid1Type
	Ssppcellid2  RegisterSsppcellid2Type
	Ssppcellid3  RegisterSsppcellid3Type
}

// RegisterSspcr0Type Control register 0, SSPCR0 on page 3-4
type RegisterSspcr0Type uint32

func (r *RegisterSspcr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSspcr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSspcr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSspcr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSspcr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSspcr0FieldDssShift = 0
	RegisterSspcr0FieldDssMask  = 0xf
)

// GetDss Data Size Select: 0000 Reserved, undefined operation. 0001 Reserved, undefined operation. 0010 Reserved, undefined operation. 0011 4-bit data. 0100 5-bit data. 0101 6-bit data. 0110 7-bit data. 0111 8-bit data. 1000 9-bit data. 1001 10-bit data. 1010 11-bit data. 1011 12-bit data. 1100 13-bit data. 1101 14-bit data. 1110 15-bit data. 1111 16-bit data.
func (r *RegisterSspcr0Type) GetDss() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSspcr0FieldDssMask) >> RegisterSspcr0FieldDssShift)
}

// SetDss Data Size Select: 0000 Reserved, undefined operation. 0001 Reserved, undefined operation. 0010 Reserved, undefined operation. 0011 4-bit data. 0100 5-bit data. 0101 6-bit data. 0110 7-bit data. 0111 8-bit data. 1000 9-bit data. 1001 10-bit data. 1010 11-bit data. 1011 12-bit data. 1100 13-bit data. 1101 14-bit data. 1110 15-bit data. 1111 16-bit data.
func (r *RegisterSspcr0Type) SetDss(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSspcr0FieldDssMask)|(uint32(value)<<RegisterSspcr0FieldDssShift))
}

const (
	RegisterSspcr0FieldFrfShift = 4
	RegisterSspcr0FieldFrfMask  = 0x30
)

// GetFrf Frame format: 00 Motorola SPI frame format. 01 TI synchronous serial frame format. 10 National Microwire frame format. 11 Reserved, undefined operation.
func (r *RegisterSspcr0Type) GetFrf() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSspcr0FieldFrfMask) >> RegisterSspcr0FieldFrfShift)
}

// SetFrf Frame format: 00 Motorola SPI frame format. 01 TI synchronous serial frame format. 10 National Microwire frame format. 11 Reserved, undefined operation.
func (r *RegisterSspcr0Type) SetFrf(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSspcr0FieldFrfMask)|(uint32(value)<<RegisterSspcr0FieldFrfShift))
}

const (
	RegisterSspcr0FieldSpoShift = 6
	RegisterSspcr0FieldSpoMask  = 0x40
)

// GetSpo SSPCLKOUT polarity, applicable to Motorola SPI frame format only. See Motorola SPI frame format on page 2-10.
func (r *RegisterSspcr0Type) GetSpo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSspcr0FieldSpoMask) != 0
}

// SetSpo SSPCLKOUT polarity, applicable to Motorola SPI frame format only. See Motorola SPI frame format on page 2-10.
func (r *RegisterSspcr0Type) SetSpo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSspcr0FieldSpoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSspcr0FieldSpoMask)
	}
}

const (
	RegisterSspcr0FieldSphShift = 7
	RegisterSspcr0FieldSphMask  = 0x80
)

// GetSph SSPCLKOUT phase, applicable to Motorola SPI frame format only. See Motorola SPI frame format on page 2-10.
func (r *RegisterSspcr0Type) GetSph() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSspcr0FieldSphMask) != 0
}

// SetSph SSPCLKOUT phase, applicable to Motorola SPI frame format only. See Motorola SPI frame format on page 2-10.
func (r *RegisterSspcr0Type) SetSph(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSspcr0FieldSphMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSspcr0FieldSphMask)
	}
}

const (
	RegisterSspcr0FieldScrShift = 8
	RegisterSspcr0FieldScrMask  = 0xff00
)

// GetScr Serial clock rate. The value SCR is used to generate the transmit and receive bit rate of the PrimeCell SSP. The bit rate is: F SSPCLK CPSDVSR x (1+SCR) where CPSDVSR is an even value from 2-254, programmed through the SSPCPSR register and SCR is a value from 0-255.
func (r *RegisterSspcr0Type) GetScr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSspcr0FieldScrMask) >> RegisterSspcr0FieldScrShift)
}

// SetScr Serial clock rate. The value SCR is used to generate the transmit and receive bit rate of the PrimeCell SSP. The bit rate is: F SSPCLK CPSDVSR x (1+SCR) where CPSDVSR is an even value from 2-254, programmed through the SSPCPSR register and SCR is a value from 0-255.
func (r *RegisterSspcr0Type) SetScr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSspcr0FieldScrMask)|(uint32(value)<<RegisterSspcr0FieldScrShift))
}

// RegisterSspcr1Type Control register 1, SSPCR1 on page 3-5
type RegisterSspcr1Type uint32

func (r *RegisterSspcr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSspcr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSspcr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSspcr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSspcr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSspcr1FieldLbmShift = 0
	RegisterSspcr1FieldLbmMask  = 0x1
)

// GetLbm Loop back mode: 0 Normal serial port operation enabled. 1 Output of transmit serial shifter is connected to input of receive serial shifter internally.
func (r *RegisterSspcr1Type) GetLbm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSspcr1FieldLbmMask) != 0
}

// SetLbm Loop back mode: 0 Normal serial port operation enabled. 1 Output of transmit serial shifter is connected to input of receive serial shifter internally.
func (r *RegisterSspcr1Type) SetLbm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSspcr1FieldLbmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSspcr1FieldLbmMask)
	}
}

const (
	RegisterSspcr1FieldSseShift = 1
	RegisterSspcr1FieldSseMask  = 0x2
)

// GetSse Synchronous serial port enable: 0 SSP operation disabled. 1 SSP operation enabled.
func (r *RegisterSspcr1Type) GetSse() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSspcr1FieldSseMask) != 0
}

// SetSse Synchronous serial port enable: 0 SSP operation disabled. 1 SSP operation enabled.
func (r *RegisterSspcr1Type) SetSse(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSspcr1FieldSseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSspcr1FieldSseMask)
	}
}

const (
	RegisterSspcr1FieldMsShift = 2
	RegisterSspcr1FieldMsMask  = 0x4
)

// GetMs Master or slave mode select. This bit can be modified only when the PrimeCell SSP is disabled, SSE=0: 0 Device configured as master, default. 1 Device configured as slave.
func (r *RegisterSspcr1Type) GetMs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSspcr1FieldMsMask) != 0
}

// SetMs Master or slave mode select. This bit can be modified only when the PrimeCell SSP is disabled, SSE=0: 0 Device configured as master, default. 1 Device configured as slave.
func (r *RegisterSspcr1Type) SetMs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSspcr1FieldMsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSspcr1FieldMsMask)
	}
}

const (
	RegisterSspcr1FieldSodShift = 3
	RegisterSspcr1FieldSodMask  = 0x8
)

// GetSod Slave-mode output disable. This bit is relevant only in the slave mode, MS=1. In multiple-slave systems, it is possible for an PrimeCell SSP master to broadcast a message to all slaves in the system while ensuring that only one slave drives data onto its serial output line. In such systems the RXD lines from multiple slaves could be tied together. To operate in such systems, the SOD bit can be set if the PrimeCell SSP slave is not supposed to drive the SSPTXD line: 0 SSP can drive the SSPTXD output in slave mode. 1 SSP must not drive the SSPTXD output in slave mode.
func (r *RegisterSspcr1Type) GetSod() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSspcr1FieldSodMask) != 0
}

// SetSod Slave-mode output disable. This bit is relevant only in the slave mode, MS=1. In multiple-slave systems, it is possible for an PrimeCell SSP master to broadcast a message to all slaves in the system while ensuring that only one slave drives data onto its serial output line. In such systems the RXD lines from multiple slaves could be tied together. To operate in such systems, the SOD bit can be set if the PrimeCell SSP slave is not supposed to drive the SSPTXD line: 0 SSP can drive the SSPTXD output in slave mode. 1 SSP must not drive the SSPTXD output in slave mode.
func (r *RegisterSspcr1Type) SetSod(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSspcr1FieldSodMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSspcr1FieldSodMask)
	}
}

// RegisterSspdrType Data register, SSPDR on page 3-6
type RegisterSspdrType uint32

func (r *RegisterSspdrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSspdrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSspdrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSspdrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSspdrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSspdrFieldDataShift = 0
	RegisterSspdrFieldDataMask  = 0xffff
)

// GetData Transmit/Receive FIFO: Read Receive FIFO. Write Transmit FIFO. You must right-justify data when the PrimeCell SSP is programmed for a data size that is less than 16 bits. Unused bits at the top are ignored by transmit logic. The receive logic automatically right-justifies.
func (r *RegisterSspdrType) GetData() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSspdrFieldDataMask) >> RegisterSspdrFieldDataShift)
}

// SetData Transmit/Receive FIFO: Read Receive FIFO. Write Transmit FIFO. You must right-justify data when the PrimeCell SSP is programmed for a data size that is less than 16 bits. Unused bits at the top are ignored by transmit logic. The receive logic automatically right-justifies.
func (r *RegisterSspdrType) SetData(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSspdrFieldDataMask)|(uint32(value)<<RegisterSspdrFieldDataShift))
}

// RegisterSspsrType Status register, SSPSR on page 3-7
type RegisterSspsrType uint32

func (r *RegisterSspsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSspsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSspsrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSspsrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSspsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSspsrFieldTfeShift = 0
	RegisterSspsrFieldTfeMask  = 0x1
)

// GetTfe Transmit FIFO empty, RO: 0 Transmit FIFO is not empty. 1 Transmit FIFO is empty.
func (r *RegisterSspsrType) GetTfe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSspsrFieldTfeMask) != 0
}

const (
	RegisterSspsrFieldTnfShift = 1
	RegisterSspsrFieldTnfMask  = 0x2
)

// GetTnf Transmit FIFO not full, RO: 0 Transmit FIFO is full. 1 Transmit FIFO is not full.
func (r *RegisterSspsrType) GetTnf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSspsrFieldTnfMask) != 0
}

const (
	RegisterSspsrFieldRneShift = 2
	RegisterSspsrFieldRneMask  = 0x4
)

// GetRne Receive FIFO not empty, RO: 0 Receive FIFO is empty. 1 Receive FIFO is not empty.
func (r *RegisterSspsrType) GetRne() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSspsrFieldRneMask) != 0
}

const (
	RegisterSspsrFieldRffShift = 3
	RegisterSspsrFieldRffMask  = 0x8
)

// GetRff Receive FIFO full, RO: 0 Receive FIFO is not full. 1 Receive FIFO is full.
func (r *RegisterSspsrType) GetRff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSspsrFieldRffMask) != 0
}

const (
	RegisterSspsrFieldBsyShift = 4
	RegisterSspsrFieldBsyMask  = 0x10
)

// GetBsy PrimeCell SSP busy flag, RO: 0 SSP is idle. 1 SSP is currently transmitting and/or receiving a frame or the transmit FIFO is not empty.
func (r *RegisterSspsrType) GetBsy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSspsrFieldBsyMask) != 0
}

// RegisterSspcpsrType Clock prescale register, SSPCPSR on page 3-8
type RegisterSspcpsrType uint32

func (r *RegisterSspcpsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSspcpsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSspcpsrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSspcpsrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSspcpsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSspcpsrFieldCpsdvsrShift = 0
	RegisterSspcpsrFieldCpsdvsrMask  = 0xff
)

// GetCpsdvsr Clock prescale divisor. Must be an even number from 2-254, depending on the frequency of SSPCLK. The least significant bit always returns zero on reads.
func (r *RegisterSspcpsrType) GetCpsdvsr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSspcpsrFieldCpsdvsrMask) >> RegisterSspcpsrFieldCpsdvsrShift)
}

// SetCpsdvsr Clock prescale divisor. Must be an even number from 2-254, depending on the frequency of SSPCLK. The least significant bit always returns zero on reads.
func (r *RegisterSspcpsrType) SetCpsdvsr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSspcpsrFieldCpsdvsrMask)|(uint32(value)<<RegisterSspcpsrFieldCpsdvsrShift))
}

// RegisterSspimscType Interrupt mask set or clear register, SSPIMSC on page 3-9
type RegisterSspimscType uint32

func (r *RegisterSspimscType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSspimscType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSspimscType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSspimscType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSspimscType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSspimscFieldRorimShift = 0
	RegisterSspimscFieldRorimMask  = 0x1
)

// GetRorim Receive overrun interrupt mask: 0 Receive FIFO written to while full condition interrupt is masked. 1 Receive FIFO written to while full condition interrupt is not masked.
func (r *RegisterSspimscType) GetRorim() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSspimscFieldRorimMask) != 0
}

// SetRorim Receive overrun interrupt mask: 0 Receive FIFO written to while full condition interrupt is masked. 1 Receive FIFO written to while full condition interrupt is not masked.
func (r *RegisterSspimscType) SetRorim(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSspimscFieldRorimMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSspimscFieldRorimMask)
	}
}

const (
	RegisterSspimscFieldRtimShift = 1
	RegisterSspimscFieldRtimMask  = 0x2
)

// GetRtim Receive timeout interrupt mask: 0 Receive FIFO not empty and no read prior to timeout period interrupt is masked. 1 Receive FIFO not empty and no read prior to timeout period interrupt is not masked.
func (r *RegisterSspimscType) GetRtim() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSspimscFieldRtimMask) != 0
}

// SetRtim Receive timeout interrupt mask: 0 Receive FIFO not empty and no read prior to timeout period interrupt is masked. 1 Receive FIFO not empty and no read prior to timeout period interrupt is not masked.
func (r *RegisterSspimscType) SetRtim(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSspimscFieldRtimMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSspimscFieldRtimMask)
	}
}

const (
	RegisterSspimscFieldRximShift = 2
	RegisterSspimscFieldRximMask  = 0x4
)

// GetRxim Receive FIFO interrupt mask: 0 Receive FIFO half full or less condition interrupt is masked. 1 Receive FIFO half full or less condition interrupt is not masked.
func (r *RegisterSspimscType) GetRxim() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSspimscFieldRximMask) != 0
}

// SetRxim Receive FIFO interrupt mask: 0 Receive FIFO half full or less condition interrupt is masked. 1 Receive FIFO half full or less condition interrupt is not masked.
func (r *RegisterSspimscType) SetRxim(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSspimscFieldRximMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSspimscFieldRximMask)
	}
}

const (
	RegisterSspimscFieldTximShift = 3
	RegisterSspimscFieldTximMask  = 0x8
)

// GetTxim Transmit FIFO interrupt mask: 0 Transmit FIFO half empty or less condition interrupt is masked. 1 Transmit FIFO half empty or less condition interrupt is not masked.
func (r *RegisterSspimscType) GetTxim() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSspimscFieldTximMask) != 0
}

// SetTxim Transmit FIFO interrupt mask: 0 Transmit FIFO half empty or less condition interrupt is masked. 1 Transmit FIFO half empty or less condition interrupt is not masked.
func (r *RegisterSspimscType) SetTxim(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSspimscFieldTximMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSspimscFieldTximMask)
	}
}

// RegisterSsprisType Raw interrupt status register, SSPRIS on page 3-10
type RegisterSsprisType uint32

func (r *RegisterSsprisType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSsprisType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSsprisType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSsprisType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSsprisType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSsprisFieldRorrisShift = 0
	RegisterSsprisFieldRorrisMask  = 0x1
)

// GetRorris Gives the raw interrupt state, prior to masking, of the SSPRORINTR interrupt
func (r *RegisterSsprisType) GetRorris() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSsprisFieldRorrisMask) != 0
}

const (
	RegisterSsprisFieldRtrisShift = 1
	RegisterSsprisFieldRtrisMask  = 0x2
)

// GetRtris Gives the raw interrupt state, prior to masking, of the SSPRTINTR interrupt
func (r *RegisterSsprisType) GetRtris() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSsprisFieldRtrisMask) != 0
}

const (
	RegisterSsprisFieldRxrisShift = 2
	RegisterSsprisFieldRxrisMask  = 0x4
)

// GetRxris Gives the raw interrupt state, prior to masking, of the SSPRXINTR interrupt
func (r *RegisterSsprisType) GetRxris() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSsprisFieldRxrisMask) != 0
}

const (
	RegisterSsprisFieldTxrisShift = 3
	RegisterSsprisFieldTxrisMask  = 0x8
)

// GetTxris Gives the raw interrupt state, prior to masking, of the SSPTXINTR interrupt
func (r *RegisterSsprisType) GetTxris() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSsprisFieldTxrisMask) != 0
}

// RegisterSspmisType Masked interrupt status register, SSPMIS on page 3-11
type RegisterSspmisType uint32

func (r *RegisterSspmisType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSspmisType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSspmisType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSspmisType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSspmisType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSspmisFieldRormisShift = 0
	RegisterSspmisFieldRormisMask  = 0x1
)

// GetRormis Gives the receive over run masked interrupt status, after masking, of the SSPRORINTR interrupt
func (r *RegisterSspmisType) GetRormis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSspmisFieldRormisMask) != 0
}

const (
	RegisterSspmisFieldRtmisShift = 1
	RegisterSspmisFieldRtmisMask  = 0x2
)

// GetRtmis Gives the receive timeout masked interrupt state, after masking, of the SSPRTINTR interrupt
func (r *RegisterSspmisType) GetRtmis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSspmisFieldRtmisMask) != 0
}

const (
	RegisterSspmisFieldRxmisShift = 2
	RegisterSspmisFieldRxmisMask  = 0x4
)

// GetRxmis Gives the receive FIFO masked interrupt state, after masking, of the SSPRXINTR interrupt
func (r *RegisterSspmisType) GetRxmis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSspmisFieldRxmisMask) != 0
}

const (
	RegisterSspmisFieldTxmisShift = 3
	RegisterSspmisFieldTxmisMask  = 0x8
)

// GetTxmis Gives the transmit FIFO masked interrupt state, after masking, of the SSPTXINTR interrupt
func (r *RegisterSspmisType) GetTxmis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSspmisFieldTxmisMask) != 0
}

// RegisterSspicrType Interrupt clear register, SSPICR on page 3-11
type RegisterSspicrType uint32

func (r *RegisterSspicrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSspicrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterSspicrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterSspicrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterSspicrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSspicrFieldRoricShift = 0
	RegisterSspicrFieldRoricMask  = 0x1
)

// GetRoric Clears the SSPRORINTR interrupt
func (r *RegisterSspicrType) GetRoric() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSspicrFieldRoricMask) != 0
}

// ClearRoric Clears the SSPRORINTR interrupt
//
// ClearRoric clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSspicrType) ClearRoric() {
	volatile.StoreUint32((*uint32)(r), RegisterSspicrFieldRoricMask)
}

const (
	RegisterSspicrFieldRticShift = 1
	RegisterSspicrFieldRticMask  = 0x2
)

// GetRtic Clears the SSPRTINTR interrupt
func (r *RegisterSspicrType) GetRtic() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSspicrFieldRticMask) != 0
}

// ClearRtic Clears the SSPRTINTR interrupt
//
// ClearRtic clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSspicrType) ClearRtic() {
	volatile.StoreUint32((*uint32)(r), RegisterSspicrFieldRticMask)
}

// RegisterSspdmacrType DMA control register, SSPDMACR on page 3-12
type RegisterSspdmacrType uint32

func (r *RegisterSspdmacrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSspdmacrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSspdmacrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSspdmacrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSspdmacrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSspdmacrFieldRxdmaeShift = 0
	RegisterSspdmacrFieldRxdmaeMask  = 0x1
)

// GetRxdmae Receive DMA Enable. If this bit is set to 1, DMA for the receive FIFO is enabled.
func (r *RegisterSspdmacrType) GetRxdmae() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSspdmacrFieldRxdmaeMask) != 0
}

// SetRxdmae Receive DMA Enable. If this bit is set to 1, DMA for the receive FIFO is enabled.
func (r *RegisterSspdmacrType) SetRxdmae(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSspdmacrFieldRxdmaeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSspdmacrFieldRxdmaeMask)
	}
}

const (
	RegisterSspdmacrFieldTxdmaeShift = 1
	RegisterSspdmacrFieldTxdmaeMask  = 0x2
)

// GetTxdmae Transmit DMA Enable. If this bit is set to 1, DMA for the transmit FIFO is enabled.
func (r *RegisterSspdmacrType) GetTxdmae() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSspdmacrFieldTxdmaeMask) != 0
}

// SetTxdmae Transmit DMA Enable. If this bit is set to 1, DMA for the transmit FIFO is enabled.
func (r *RegisterSspdmacrType) SetTxdmae(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSspdmacrFieldTxdmaeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSspdmacrFieldTxdmaeMask)
	}
}

// RegisterSspperiphid0Type Peripheral identification registers, SSPPeriphID0-3 on page 3-13
type RegisterSspperiphid0Type uint32

func (r *RegisterSspperiphid0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSspperiphid0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSspperiphid0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSspperiphid0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSspperiphid0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSspperiphid0FieldPartnumber0Shift = 0
	RegisterSspperiphid0FieldPartnumber0Mask  = 0xff
)

// GetPartnumber0 These bits read back as 0x22
func (r *RegisterSspperiphid0Type) GetPartnumber0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSspperiphid0FieldPartnumber0Mask) >> RegisterSspperiphid0FieldPartnumber0Shift)
}

// RegisterSspperiphid1Type Peripheral identification registers, SSPPeriphID0-3 on page 3-13
type RegisterSspperiphid1Type uint32

func (r *RegisterSspperiphid1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSspperiphid1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSspperiphid1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSspperiphid1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSspperiphid1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSspperiphid1FieldPartnumber1Shift = 0
	RegisterSspperiphid1FieldPartnumber1Mask  = 0xf
)

// GetPartnumber1 These bits read back as 0x0
func (r *RegisterSspperiphid1Type) GetPartnumber1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSspperiphid1FieldPartnumber1Mask) >> RegisterSspperiphid1FieldPartnumber1Shift)
}

const (
	RegisterSspperiphid1FieldDesigner0Shift = 4
	RegisterSspperiphid1FieldDesigner0Mask  = 0xf0
)

// GetDesigner0 These bits read back as 0x1
func (r *RegisterSspperiphid1Type) GetDesigner0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSspperiphid1FieldDesigner0Mask) >> RegisterSspperiphid1FieldDesigner0Shift)
}

// RegisterSspperiphid2Type Peripheral identification registers, SSPPeriphID0-3 on page 3-13
type RegisterSspperiphid2Type uint32

func (r *RegisterSspperiphid2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSspperiphid2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSspperiphid2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSspperiphid2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSspperiphid2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSspperiphid2FieldDesigner1Shift = 0
	RegisterSspperiphid2FieldDesigner1Mask  = 0xf
)

// GetDesigner1 These bits read back as 0x4
func (r *RegisterSspperiphid2Type) GetDesigner1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSspperiphid2FieldDesigner1Mask) >> RegisterSspperiphid2FieldDesigner1Shift)
}

const (
	RegisterSspperiphid2FieldRevisionShift = 4
	RegisterSspperiphid2FieldRevisionMask  = 0xf0
)

// GetRevision These bits return the peripheral revision
func (r *RegisterSspperiphid2Type) GetRevision() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSspperiphid2FieldRevisionMask) >> RegisterSspperiphid2FieldRevisionShift)
}

// RegisterSspperiphid3Type Peripheral identification registers, SSPPeriphID0-3 on page 3-13
type RegisterSspperiphid3Type uint32

func (r *RegisterSspperiphid3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSspperiphid3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSspperiphid3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSspperiphid3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSspperiphid3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSspperiphid3FieldConfigurationShift = 0
	RegisterSspperiphid3FieldConfigurationMask  = 0xff
)

// GetConfiguration These bits read back as 0x00
func (r *RegisterSspperiphid3Type) GetConfiguration() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSspperiphid3FieldConfigurationMask) >> RegisterSspperiphid3FieldConfigurationShift)
}

// RegisterSsppcellid0Type PrimeCell identification registers, SSPPCellID0-3 on page 3-16
type RegisterSsppcellid0Type uint32

func (r *RegisterSsppcellid0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSsppcellid0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSsppcellid0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSsppcellid0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSsppcellid0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSsppcellid0FieldSsppcellid0Shift = 0
	RegisterSsppcellid0FieldSsppcellid0Mask  = 0xff
)

// GetSsppcellid0 These bits read back as 0x0D
func (r *RegisterSsppcellid0Type) GetSsppcellid0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSsppcellid0FieldSsppcellid0Mask) >> RegisterSsppcellid0FieldSsppcellid0Shift)
}

// RegisterSsppcellid1Type PrimeCell identification registers, SSPPCellID0-3 on page 3-16
type RegisterSsppcellid1Type uint32

func (r *RegisterSsppcellid1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSsppcellid1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSsppcellid1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSsppcellid1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSsppcellid1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSsppcellid1FieldSsppcellid1Shift = 0
	RegisterSsppcellid1FieldSsppcellid1Mask  = 0xff
)

// GetSsppcellid1 These bits read back as 0xF0
func (r *RegisterSsppcellid1Type) GetSsppcellid1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSsppcellid1FieldSsppcellid1Mask) >> RegisterSsppcellid1FieldSsppcellid1Shift)
}

// RegisterSsppcellid2Type PrimeCell identification registers, SSPPCellID0-3 on page 3-16
type RegisterSsppcellid2Type uint32

func (r *RegisterSsppcellid2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSsppcellid2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSsppcellid2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSsppcellid2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSsppcellid2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSsppcellid2FieldSsppcellid2Shift = 0
	RegisterSsppcellid2FieldSsppcellid2Mask  = 0xff
)

// GetSsppcellid2 These bits read back as 0x05
func (r *RegisterSsppcellid2Type) GetSsppcellid2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSsppcellid2FieldSsppcellid2Mask) >> RegisterSsppcellid2FieldSsppcellid2Shift)
}

// RegisterSsppcellid3Type PrimeCell identification registers, SSPPCellID0-3 on page 3-16
type RegisterSsppcellid3Type uint32

func (r *RegisterSsppcellid3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSsppcellid3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSsppcellid3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSsppcellid3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSsppcellid3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSsppcellid3FieldSsppcellid3Shift = 0
	RegisterSsppcellid3FieldSsppcellid3Mask  = 0xff
)

// GetSsppcellid3 These bits read back as 0xB1
func (r *RegisterSsppcellid3Type) GetSsppcellid3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSsppcellid3FieldSsppcellid3Mask) >> RegisterSsppcellid3FieldSsppcellid3Shift)
}
