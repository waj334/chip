//go:build arm && cortexm && cortexm33 && armv8m_main && thumb && rp2350

package qmi

import (
	"unsafe"
	"volatile"
)

var (
	Qmi = (*_qmi)(unsafe.Pointer(uintptr(0x400d0000)))
)

type _qmi struct {
	Directcsr RegisterDirectcsrType
	Directtx  RegisterDirecttxType
	Directrx  RegisterDirectrxType
	M0timing  RegisterM0timingType
	M0rfmt    RegisterM0rfmtType
	M0rcmd    RegisterM0rcmdType
	M0wfmt    RegisterM0wfmtType
	M0wcmd    RegisterM0wcmdType
	M1timing  RegisterM1timingType
	M1rfmt    RegisterM1rfmtType
	M1rcmd    RegisterM1rcmdType
	M1wfmt    RegisterM1wfmtType
	M1wcmd    RegisterM1wcmdType
	Atrans0   RegisterAtrans0Type
	Atrans1   RegisterAtrans1Type
	Atrans2   RegisterAtrans2Type
	Atrans3   RegisterAtrans3Type
	Atrans4   RegisterAtrans4Type
	Atrans5   RegisterAtrans5Type
	Atrans6   RegisterAtrans6Type
	Atrans7   RegisterAtrans7Type
}

// RegisterDirectcsrType Control and status for direct serial mode Direct serial mode allows the processor to send and receive raw serial frames, for programming, configuration and control of the external memory devices. Only SPI mode 0 (CPOL=0 CPHA=0) is supported.
type RegisterDirectcsrType uint32

func (r *RegisterDirectcsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDirectcsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDirectcsrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDirectcsrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDirectcsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDirectcsrFieldEnShift = 0
	RegisterDirectcsrFieldEnMask  = 0x1
)

// GetEn Enable direct mode. In direct mode, software controls the chip select lines, and can perform direct SPI transfers by pushing data to the DIRECT_TX FIFO, and popping the same amount of data from the DIRECT_RX FIFO. Memory-mapped accesses will generate bus errors when direct serial mode is enabled.
func (r *RegisterDirectcsrType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirectcsrFieldEnMask) != 0
}

// SetEn Enable direct mode. In direct mode, software controls the chip select lines, and can perform direct SPI transfers by pushing data to the DIRECT_TX FIFO, and popping the same amount of data from the DIRECT_RX FIFO. Memory-mapped accesses will generate bus errors when direct serial mode is enabled.
func (r *RegisterDirectcsrType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirectcsrFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirectcsrFieldEnMask)
	}
}

const (
	RegisterDirectcsrFieldBusyShift = 1
	RegisterDirectcsrFieldBusyMask  = 0x2
)

// GetBusy Direct mode busy flag. If 1, data is currently being shifted in/out (or would be if the interface were not stalled on the RX FIFO), and the chip select must not yet be deasserted. The busy flag will also be set to 1 if a memory-mapped transfer is still in progress when direct mode is enabled. Direct mode blocks new memory-mapped transfers, but can't halt a transfer that is already in progress. If there is a chance that memory-mapped transfers may be in progress, the busy flag should be polled for 0 before asserting the chip select. (In practice you will usually discover this timing condition through other means, because any subsequent memory-mapped transfers when direct mode is enabled will return bus errors, which are difficult to ignore.)
func (r *RegisterDirectcsrType) GetBusy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirectcsrFieldBusyMask) != 0
}

const (
	RegisterDirectcsrFieldAssertcs0nShift = 2
	RegisterDirectcsrFieldAssertcs0nMask  = 0x4
)

// GetAssertcs0n When 1, assert (i.e. drive low) the CS0n chip select line. Note that this applies even when DIRECT_CSR_EN is 0.
func (r *RegisterDirectcsrType) GetAssertcs0n() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirectcsrFieldAssertcs0nMask) != 0
}

// SetAssertcs0n When 1, assert (i.e. drive low) the CS0n chip select line. Note that this applies even when DIRECT_CSR_EN is 0.
func (r *RegisterDirectcsrType) SetAssertcs0n(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirectcsrFieldAssertcs0nMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirectcsrFieldAssertcs0nMask)
	}
}

const (
	RegisterDirectcsrFieldAssertcs1nShift = 3
	RegisterDirectcsrFieldAssertcs1nMask  = 0x8
)

// GetAssertcs1n When 1, assert (i.e. drive low) the CS1n chip select line. Note that this applies even when DIRECT_CSR_EN is 0.
func (r *RegisterDirectcsrType) GetAssertcs1n() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirectcsrFieldAssertcs1nMask) != 0
}

// SetAssertcs1n When 1, assert (i.e. drive low) the CS1n chip select line. Note that this applies even when DIRECT_CSR_EN is 0.
func (r *RegisterDirectcsrType) SetAssertcs1n(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirectcsrFieldAssertcs1nMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirectcsrFieldAssertcs1nMask)
	}
}

const (
	RegisterDirectcsrFieldAutocs0nShift = 6
	RegisterDirectcsrFieldAutocs0nMask  = 0x40
)

// GetAutocs0n When 1, automatically assert the CS0n chip select line whenever the BUSY flag is set.
func (r *RegisterDirectcsrType) GetAutocs0n() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirectcsrFieldAutocs0nMask) != 0
}

// SetAutocs0n When 1, automatically assert the CS0n chip select line whenever the BUSY flag is set.
func (r *RegisterDirectcsrType) SetAutocs0n(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirectcsrFieldAutocs0nMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirectcsrFieldAutocs0nMask)
	}
}

const (
	RegisterDirectcsrFieldAutocs1nShift = 7
	RegisterDirectcsrFieldAutocs1nMask  = 0x80
)

// GetAutocs1n When 1, automatically assert the CS1n chip select line whenever the BUSY flag is set.
func (r *RegisterDirectcsrType) GetAutocs1n() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirectcsrFieldAutocs1nMask) != 0
}

// SetAutocs1n When 1, automatically assert the CS1n chip select line whenever the BUSY flag is set.
func (r *RegisterDirectcsrType) SetAutocs1n(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirectcsrFieldAutocs1nMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirectcsrFieldAutocs1nMask)
	}
}

const (
	RegisterDirectcsrFieldTxfullShift = 10
	RegisterDirectcsrFieldTxfullMask  = 0x400
)

// GetTxfull When 1, the DIRECT_TX FIFO is currently full. If the processor tries to write more data, that data will be ignored.
func (r *RegisterDirectcsrType) GetTxfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirectcsrFieldTxfullMask) != 0
}

const (
	RegisterDirectcsrFieldTxemptyShift = 11
	RegisterDirectcsrFieldTxemptyMask  = 0x800
)

// GetTxempty When 1, the DIRECT_TX FIFO is currently empty. Unless the processor pushes more data, transmission will stop and BUSY will go low once the current 8-bit serial frame completes.
func (r *RegisterDirectcsrType) GetTxempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirectcsrFieldTxemptyMask) != 0
}

const (
	RegisterDirectcsrFieldTxlevelShift = 12
	RegisterDirectcsrFieldTxlevelMask  = 0x7000
)

// GetTxlevel Current level of DIRECT_TX FIFO
func (r *RegisterDirectcsrType) GetTxlevel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDirectcsrFieldTxlevelMask) >> RegisterDirectcsrFieldTxlevelShift)
}

const (
	RegisterDirectcsrFieldRxemptyShift = 16
	RegisterDirectcsrFieldRxemptyMask  = 0x10000
)

// GetRxempty When 1, the DIRECT_RX FIFO is currently empty. If the processor attempts to read more data, the FIFO state is not affected, but the value returned to the processor is undefined.
func (r *RegisterDirectcsrType) GetRxempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirectcsrFieldRxemptyMask) != 0
}

const (
	RegisterDirectcsrFieldRxfullShift = 17
	RegisterDirectcsrFieldRxfullMask  = 0x20000
)

// GetRxfull When 1, the DIRECT_RX FIFO is currently full. The serial interface will be stalled until data is popped; the interface will not begin a new serial frame when the DIRECT_TX FIFO is empty or the DIRECT_RX FIFO is full.
func (r *RegisterDirectcsrType) GetRxfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDirectcsrFieldRxfullMask) != 0
}

const (
	RegisterDirectcsrFieldRxlevelShift = 18
	RegisterDirectcsrFieldRxlevelMask  = 0x1c0000
)

// GetRxlevel Current level of DIRECT_RX FIFO
func (r *RegisterDirectcsrType) GetRxlevel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDirectcsrFieldRxlevelMask) >> RegisterDirectcsrFieldRxlevelShift)
}

const (
	RegisterDirectcsrFieldClkdivShift = 22
	RegisterDirectcsrFieldClkdivMask  = 0x3fc00000
)

// GetClkdiv Clock divisor for direct serial mode. Divisors of 1..255 are encoded directly, and the maximum divisor of 256 is encoded by a value of CLKDIV=0. The clock divisor can be changed on-the-fly by software, without halting or otherwise coordinating with the serial interface. The serial interface will sample the latest clock divisor each time it begins the transmission of a new byte.
func (r *RegisterDirectcsrType) GetClkdiv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDirectcsrFieldClkdivMask) >> RegisterDirectcsrFieldClkdivShift)
}

// SetClkdiv Clock divisor for direct serial mode. Divisors of 1..255 are encoded directly, and the maximum divisor of 256 is encoded by a value of CLKDIV=0. The clock divisor can be changed on-the-fly by software, without halting or otherwise coordinating with the serial interface. The serial interface will sample the latest clock divisor each time it begins the transmission of a new byte.
func (r *RegisterDirectcsrType) SetClkdiv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDirectcsrFieldClkdivMask)|(uint32(value)<<RegisterDirectcsrFieldClkdivShift))
}

const (
	RegisterDirectcsrFieldRxdelayShift = 30
	RegisterDirectcsrFieldRxdelayMask  = 0xc0000000
)

// GetRxdelay Delay the read data sample timing, in units of one half of a system clock cycle. (Not necessarily half of an SCK cycle.)
func (r *RegisterDirectcsrType) GetRxdelay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDirectcsrFieldRxdelayMask) >> RegisterDirectcsrFieldRxdelayShift)
}

// SetRxdelay Delay the read data sample timing, in units of one half of a system clock cycle. (Not necessarily half of an SCK cycle.)
func (r *RegisterDirectcsrType) SetRxdelay(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDirectcsrFieldRxdelayMask)|(uint32(value)<<RegisterDirectcsrFieldRxdelayShift))
}

// RegisterDirecttxType Transmit FIFO for direct mode
type RegisterDirecttxType uint32

func (r *RegisterDirecttxType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDirecttxType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDirecttxType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDirecttxType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDirecttxType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDirecttxFieldDataShift = 0
	RegisterDirecttxFieldDataMask  = 0xffff
)

// SetData Data pushed here will be clocked out falling edges of SCK (or before the very first rising edge of SCK, if this is the first pulse). For each byte clocked out, the interface will simultaneously sample one byte, on rising edges of SCK, and push this to the DIRECT_RX FIFO. For 16-bit data, the least-significant byte is transmitted first.
func (r *RegisterDirecttxType) SetData(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDirecttxFieldDataMask)|(uint32(value)<<RegisterDirecttxFieldDataShift))
}

type RegisterDirecttxFieldIwidthEnumType uint8

const (
	// RegisterDirecttxFieldIwidthEnumS Single width
	RegisterDirecttxFieldIwidthEnumS RegisterDirecttxFieldIwidthEnumType = 0x0

	// RegisterDirecttxFieldIwidthEnumD Dual width
	RegisterDirecttxFieldIwidthEnumD RegisterDirecttxFieldIwidthEnumType = 0x1

	// RegisterDirecttxFieldIwidthEnumQ Quad width
	RegisterDirecttxFieldIwidthEnumQ RegisterDirecttxFieldIwidthEnumType = 0x2

	RegisterDirecttxFieldIwidthShift = 16
	RegisterDirecttxFieldIwidthMask  = 0x30000
)

// SetIwidth Configure whether this FIFO record is transferred with single/dual/quad interface width (0/1/2). Different widths can be mixed freely.
func (r *RegisterDirecttxType) SetIwidth(value RegisterDirecttxFieldIwidthEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDirecttxFieldIwidthMask)|(uint32(value)<<RegisterDirecttxFieldIwidthShift))
}

const (
	RegisterDirecttxFieldDwidthShift = 18
	RegisterDirecttxFieldDwidthMask  = 0x40000
)

// SetDwidth Data width. If 0, hardware will transmit the 8 LSBs of the DIRECT_TX DATA field, and return an 8-bit value in the 8 LSBs of DIRECT_RX. If 1, the full 16-bit width is used. 8-bit and 16-bit transfers can be mixed freely.
func (r *RegisterDirecttxType) SetDwidth(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirecttxFieldDwidthMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirecttxFieldDwidthMask)
	}
}

const (
	RegisterDirecttxFieldOeShift = 19
	RegisterDirecttxFieldOeMask  = 0x80000
)

// SetOe Output enable (active-high). For single width (SPI), this field is ignored, and SD0 is always set to output, with SD1 always set to input. For dual and quad width (DSPI/QSPI), this sets whether the relevant SDx pads are set to output whilst transferring this FIFO record. In this case the command/address should have OE set, and the data transfer should have OE set or clear depending on the direction of the transfer.
func (r *RegisterDirecttxType) SetOe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirecttxFieldOeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirecttxFieldOeMask)
	}
}

const (
	RegisterDirecttxFieldNopushShift = 20
	RegisterDirecttxFieldNopushMask  = 0x100000
)

// SetNopush Inhibit the RX FIFO push that would correspond to this TX FIFO entry. Useful to avoid garbage appearing in the RX FIFO when pushing the command at the beginning of a SPI transfer.
func (r *RegisterDirecttxType) SetNopush(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDirecttxFieldNopushMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDirecttxFieldNopushMask)
	}
}

// RegisterDirectrxType Receive FIFO for direct mode
type RegisterDirectrxType uint32

func (r *RegisterDirectrxType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDirectrxType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDirectrxType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDirectrxType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDirectrxType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDirectrxFieldDirectrxShift = 0
	RegisterDirectrxFieldDirectrxMask  = 0xffff
)

// GetDirectrx With each byte clocked out on the serial interface, one byte will simultaneously be clocked in, and will appear in this FIFO. The serial interface will stall when this FIFO is full, to avoid dropping data. When 16-bit data is pushed into the TX FIFO, the corresponding RX FIFO push will also contain 16 bits of data. The least-significant byte is the first one received.
func (r *RegisterDirectrxType) GetDirectrx() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDirectrxFieldDirectrxMask) >> RegisterDirectrxFieldDirectrxShift)
}

// RegisterM0timingType Timing configuration register for memory address window 0.
type RegisterM0timingType uint32

func (r *RegisterM0timingType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterM0timingType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterM0timingType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterM0timingType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterM0timingType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterM0timingFieldClkdivShift = 0
	RegisterM0timingFieldClkdivMask  = 0xff
)

// GetClkdiv Clock divisor. Odd and even divisors are supported. Defines the SCK clock period in units of 1 system clock cycle. Divisors 1..255 are encoded directly, and a divisor of 256 is encoded with a value of CLKDIV=0. The clock divisor can be changed on-the-fly, even when the QMI is currently accessing memory in this address window. All other parameters must only be changed when the QMI is idle. If software is increasing CLKDIV in anticipation of an increase in the system clock frequency, a dummy access to either memory window (and appropriate processor barriers/fences) must be inserted after the Mx_TIMING write to ensure the SCK divisor change is in effect _before_ the system clock is changed.
func (r *RegisterM0timingType) GetClkdiv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterM0timingFieldClkdivMask) >> RegisterM0timingFieldClkdivShift)
}

// SetClkdiv Clock divisor. Odd and even divisors are supported. Defines the SCK clock period in units of 1 system clock cycle. Divisors 1..255 are encoded directly, and a divisor of 256 is encoded with a value of CLKDIV=0. The clock divisor can be changed on-the-fly, even when the QMI is currently accessing memory in this address window. All other parameters must only be changed when the QMI is idle. If software is increasing CLKDIV in anticipation of an increase in the system clock frequency, a dummy access to either memory window (and appropriate processor barriers/fences) must be inserted after the Mx_TIMING write to ensure the SCK divisor change is in effect _before_ the system clock is changed.
func (r *RegisterM0timingType) SetClkdiv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM0timingFieldClkdivMask)|(uint32(value)<<RegisterM0timingFieldClkdivShift))
}

const (
	RegisterM0timingFieldRxdelayShift = 8
	RegisterM0timingFieldRxdelayMask  = 0x700
)

// GetRxdelay Delay the read data sample timing, in units of one half of a system clock cycle. (Not necessarily half of an SCK cycle.) An RXDELAY of 0 means the sample is captured at the SDI input registers simultaneously with the rising edge of SCK launched from the SCK output register. At higher SCK frequencies, RXDELAY may need to be increased to account for the round trip delay of the pads, and the clock-to-Q delay of the QSPI memory device.
func (r *RegisterM0timingType) GetRxdelay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterM0timingFieldRxdelayMask) >> RegisterM0timingFieldRxdelayShift)
}

// SetRxdelay Delay the read data sample timing, in units of one half of a system clock cycle. (Not necessarily half of an SCK cycle.) An RXDELAY of 0 means the sample is captured at the SDI input registers simultaneously with the rising edge of SCK launched from the SCK output register. At higher SCK frequencies, RXDELAY may need to be increased to account for the round trip delay of the pads, and the clock-to-Q delay of the QSPI memory device.
func (r *RegisterM0timingType) SetRxdelay(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM0timingFieldRxdelayMask)|(uint32(value)<<RegisterM0timingFieldRxdelayShift))
}

const (
	RegisterM0timingFieldMindeselectShift = 12
	RegisterM0timingFieldMindeselectMask  = 0x1f000
)

// GetMindeselect After this window's chip select is deasserted, it remains deasserted for half an SCK cycle (rounded up to an integer number of system clock cycles), plus MIN_DESELECT additional system clock cycles, before the QMI reasserts either chip select pin. Nonzero values may be required for PSRAM devices which enforce a longer minimum CS deselect time, so that they can perform internal DRAM refresh cycles whilst deselected.
func (r *RegisterM0timingType) GetMindeselect() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterM0timingFieldMindeselectMask) >> RegisterM0timingFieldMindeselectShift)
}

// SetMindeselect After this window's chip select is deasserted, it remains deasserted for half an SCK cycle (rounded up to an integer number of system clock cycles), plus MIN_DESELECT additional system clock cycles, before the QMI reasserts either chip select pin. Nonzero values may be required for PSRAM devices which enforce a longer minimum CS deselect time, so that they can perform internal DRAM refresh cycles whilst deselected.
func (r *RegisterM0timingType) SetMindeselect(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM0timingFieldMindeselectMask)|(uint32(value)<<RegisterM0timingFieldMindeselectShift))
}

const (
	RegisterM0timingFieldMaxselectShift = 17
	RegisterM0timingFieldMaxselectMask  = 0x7e0000
)

// GetMaxselect Enforce a maximum assertion duration for this window's chip select, in units of 64 system clock cycles. If 0, the QMI is permitted to keep the chip select asserted indefinitely when servicing sequential memory accesses (see COOLDOWN). This feature is required to meet timing constraints of PSRAM devices, which specify a maximum chip select assertion so they can perform DRAM refresh cycles. See also MIN_DESELECT, which can enforce a minimum deselect time. If a memory access is in progress at the time MAX_SELECT is reached, the QMI will wait for the access to complete before deasserting the chip select. This additional time must be accounted for to calculate a safe MAX_SELECT value. In the worst case, this may be a fully-formed serial transfer, including command prefix and address, with a data payload as large as one cache line.
func (r *RegisterM0timingType) GetMaxselect() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterM0timingFieldMaxselectMask) >> RegisterM0timingFieldMaxselectShift)
}

// SetMaxselect Enforce a maximum assertion duration for this window's chip select, in units of 64 system clock cycles. If 0, the QMI is permitted to keep the chip select asserted indefinitely when servicing sequential memory accesses (see COOLDOWN). This feature is required to meet timing constraints of PSRAM devices, which specify a maximum chip select assertion so they can perform DRAM refresh cycles. See also MIN_DESELECT, which can enforce a minimum deselect time. If a memory access is in progress at the time MAX_SELECT is reached, the QMI will wait for the access to complete before deasserting the chip select. This additional time must be accounted for to calculate a safe MAX_SELECT value. In the worst case, this may be a fully-formed serial transfer, including command prefix and address, with a data payload as large as one cache line.
func (r *RegisterM0timingType) SetMaxselect(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM0timingFieldMaxselectMask)|(uint32(value)<<RegisterM0timingFieldMaxselectShift))
}

const (
	RegisterM0timingFieldSelectholdShift = 23
	RegisterM0timingFieldSelectholdMask  = 0x1800000
)

// GetSelecthold Add up to three additional system clock cycles of active hold between the last falling edge of SCK and the deassertion of this window's chip select. The default hold time is one system clock cycle. Note that flash datasheets usually give chip select active hold time from the last *rising* edge of SCK, and so even zero hold from the last falling edge would be safe. Note that this is a minimum hold time guaranteed by the QMI: the actual chip select active hold may be slightly longer for read transfers with low clock divisors and/or high sample delays. Specifically, if the point two cycles after the last RX data sample is later than the last SCK falling edge, then the hold time is measured from *this* point. Note also that, in case the final SCK pulse is masked to save energy (true for non-DTR reads when COOLDOWN is disabled or PAGE_BREAK is reached), all of QMI's timing logic behaves as though the clock pulse were still present. The SELECT_HOLD time is applied from the point where the last SCK falling edge would be if the clock pulse were not masked.
func (r *RegisterM0timingType) GetSelecthold() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterM0timingFieldSelectholdMask) >> RegisterM0timingFieldSelectholdShift)
}

// SetSelecthold Add up to three additional system clock cycles of active hold between the last falling edge of SCK and the deassertion of this window's chip select. The default hold time is one system clock cycle. Note that flash datasheets usually give chip select active hold time from the last *rising* edge of SCK, and so even zero hold from the last falling edge would be safe. Note that this is a minimum hold time guaranteed by the QMI: the actual chip select active hold may be slightly longer for read transfers with low clock divisors and/or high sample delays. Specifically, if the point two cycles after the last RX data sample is later than the last SCK falling edge, then the hold time is measured from *this* point. Note also that, in case the final SCK pulse is masked to save energy (true for non-DTR reads when COOLDOWN is disabled or PAGE_BREAK is reached), all of QMI's timing logic behaves as though the clock pulse were still present. The SELECT_HOLD time is applied from the point where the last SCK falling edge would be if the clock pulse were not masked.
func (r *RegisterM0timingType) SetSelecthold(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM0timingFieldSelectholdMask)|(uint32(value)<<RegisterM0timingFieldSelectholdShift))
}

const (
	RegisterM0timingFieldSelectsetupShift = 25
	RegisterM0timingFieldSelectsetupMask  = 0x2000000
)

// GetSelectsetup Add up to one additional system clock cycle of setup between chip select assertion and the first rising edge of SCK. The default setup time is one half SCK period, which is usually sufficient except for very high SCK frequencies with some flash devices.
func (r *RegisterM0timingType) GetSelectsetup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterM0timingFieldSelectsetupMask) != 0
}

// SetSelectsetup Add up to one additional system clock cycle of setup between chip select assertion and the first rising edge of SCK. The default setup time is one half SCK period, which is usually sufficient except for very high SCK frequencies with some flash devices.
func (r *RegisterM0timingType) SetSelectsetup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterM0timingFieldSelectsetupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterM0timingFieldSelectsetupMask)
	}
}

type RegisterM0timingFieldPagebreakEnumType uint8

const (
	// RegisterM0timingFieldPagebreakEnumNone No page boundary is enforced
	RegisterM0timingFieldPagebreakEnumNone RegisterM0timingFieldPagebreakEnumType = 0x0

	// RegisterM0timingFieldPagebreakEnum256 Break bursts crossing a 256-byte page boundary
	RegisterM0timingFieldPagebreakEnum256 RegisterM0timingFieldPagebreakEnumType = 0x1

	// RegisterM0timingFieldPagebreakEnum1024 Break bursts crossing a 1024-byte quad-page boundary
	RegisterM0timingFieldPagebreakEnum1024 RegisterM0timingFieldPagebreakEnumType = 0x2

	// RegisterM0timingFieldPagebreakEnum4096 Break bursts crossing a 4096-byte sector boundary
	RegisterM0timingFieldPagebreakEnum4096 RegisterM0timingFieldPagebreakEnumType = 0x3

	RegisterM0timingFieldPagebreakShift = 28
	RegisterM0timingFieldPagebreakMask  = 0x30000000
)

// GetPagebreak When page break is enabled, chip select will automatically deassert when crossing certain power-of-2-aligned address boundaries. The next access will always begin a new read/write SPI burst, even if the address of the next access follows in sequence with the last access before the page boundary. Some flash and PSRAM devices forbid crossing page boundaries with a single read/write transfer, or restrict the operating frequency for transfers that do cross page a boundary. This option allows the QMI to safely support those devices. This field has no effect when COOLDOWN is disabled.
func (r *RegisterM0timingType) GetPagebreak() RegisterM0timingFieldPagebreakEnumType {
	return RegisterM0timingFieldPagebreakEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterM0timingFieldPagebreakMask) >> RegisterM0timingFieldPagebreakShift)
}

// SetPagebreak When page break is enabled, chip select will automatically deassert when crossing certain power-of-2-aligned address boundaries. The next access will always begin a new read/write SPI burst, even if the address of the next access follows in sequence with the last access before the page boundary. Some flash and PSRAM devices forbid crossing page boundaries with a single read/write transfer, or restrict the operating frequency for transfers that do cross page a boundary. This option allows the QMI to safely support those devices. This field has no effect when COOLDOWN is disabled.
func (r *RegisterM0timingType) SetPagebreak(value RegisterM0timingFieldPagebreakEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM0timingFieldPagebreakMask)|(uint32(value)<<RegisterM0timingFieldPagebreakShift))
}

const (
	RegisterM0timingFieldCooldownShift = 30
	RegisterM0timingFieldCooldownMask  = 0xc0000000
)

// GetCooldown Chip select cooldown period. When a memory transfer finishes, the chip select remains asserted for 64 x COOLDOWN system clock cycles, plus half an SCK clock period (rounded up for odd SCK divisors). After this cooldown expires, the chip select is always deasserted to save power. If the next memory access arrives within the cooldown period, the QMI may be able to append more SCK cycles to the currently ongoing SPI transfer, rather than starting a new transfer. This reduces access latency and increases bus throughput. Specifically, the next access must be in the same direction (read/write), access the same memory window (chip select 0/1), and follow sequentially the address of the last transfer. If any of these are false, the new access will first deassert the chip select, then begin a new transfer. If COOLDOWN is 0, the address alignment configured by PAGEBREAK has been reached, or the total chip select assertion limit MAX_SELECT has been reached, the cooldown period is skipped, and the chip select will always be deasserted one half SCK period after the transfer finishes.
func (r *RegisterM0timingType) GetCooldown() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterM0timingFieldCooldownMask) >> RegisterM0timingFieldCooldownShift)
}

// SetCooldown Chip select cooldown period. When a memory transfer finishes, the chip select remains asserted for 64 x COOLDOWN system clock cycles, plus half an SCK clock period (rounded up for odd SCK divisors). After this cooldown expires, the chip select is always deasserted to save power. If the next memory access arrives within the cooldown period, the QMI may be able to append more SCK cycles to the currently ongoing SPI transfer, rather than starting a new transfer. This reduces access latency and increases bus throughput. Specifically, the next access must be in the same direction (read/write), access the same memory window (chip select 0/1), and follow sequentially the address of the last transfer. If any of these are false, the new access will first deassert the chip select, then begin a new transfer. If COOLDOWN is 0, the address alignment configured by PAGEBREAK has been reached, or the total chip select assertion limit MAX_SELECT has been reached, the cooldown period is skipped, and the chip select will always be deasserted one half SCK period after the transfer finishes.
func (r *RegisterM0timingType) SetCooldown(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM0timingFieldCooldownMask)|(uint32(value)<<RegisterM0timingFieldCooldownShift))
}

// RegisterM0rfmtType Read transfer format configuration for memory address window 0. Configure the bus width of each transfer phase individually, and configure the length or presence of the command prefix, command suffix and dummy/turnaround transfer phases. Only 24-bit addresses are supported. The reset value of the M0_RFMT register is configured to support a basic 03h serial read transfer with no additional configuration.
type RegisterM0rfmtType uint32

func (r *RegisterM0rfmtType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterM0rfmtType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterM0rfmtType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterM0rfmtType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterM0rfmtType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterM0rfmtFieldPrefix_widthEnumType uint8

const (
	// RegisterM0rfmtFieldPrefixwidthEnumS Single width
	RegisterM0rfmtFieldPrefixwidthEnumS RegisterM0rfmtFieldPrefix_widthEnumType = 0x0

	// RegisterM0rfmtFieldPrefixwidthEnumD Dual width
	RegisterM0rfmtFieldPrefixwidthEnumD RegisterM0rfmtFieldPrefix_widthEnumType = 0x1

	// RegisterM0rfmtFieldPrefixwidthEnumQ Quad width
	RegisterM0rfmtFieldPrefixwidthEnumQ RegisterM0rfmtFieldPrefix_widthEnumType = 0x2

	RegisterM0rfmtFieldPrefixwidthShift = 0
	RegisterM0rfmtFieldPrefixwidthMask  = 0x3
)

// GetPrefixwidth The transfer width used for the command prefix, if any
func (r *RegisterM0rfmtType) GetPrefixwidth() RegisterM0rfmtFieldPrefix_widthEnumType {
	return RegisterM0rfmtFieldPrefix_widthEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterM0rfmtFieldPrefixwidthMask) >> RegisterM0rfmtFieldPrefixwidthShift)
}

// SetPrefixwidth The transfer width used for the command prefix, if any
func (r *RegisterM0rfmtType) SetPrefixwidth(value RegisterM0rfmtFieldPrefix_widthEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM0rfmtFieldPrefixwidthMask)|(uint32(value)<<RegisterM0rfmtFieldPrefixwidthShift))
}

type RegisterM0rfmtFieldAddr_widthEnumType uint8

const (
	// RegisterM0rfmtFieldAddrwidthEnumS Single width
	RegisterM0rfmtFieldAddrwidthEnumS RegisterM0rfmtFieldAddr_widthEnumType = 0x0

	// RegisterM0rfmtFieldAddrwidthEnumD Dual width
	RegisterM0rfmtFieldAddrwidthEnumD RegisterM0rfmtFieldAddr_widthEnumType = 0x1

	// RegisterM0rfmtFieldAddrwidthEnumQ Quad width
	RegisterM0rfmtFieldAddrwidthEnumQ RegisterM0rfmtFieldAddr_widthEnumType = 0x2

	RegisterM0rfmtFieldAddrwidthShift = 2
	RegisterM0rfmtFieldAddrwidthMask  = 0xc
)

// GetAddrwidth The transfer width used for the address. The address phase always transfers 24 bits in total.
func (r *RegisterM0rfmtType) GetAddrwidth() RegisterM0rfmtFieldAddr_widthEnumType {
	return RegisterM0rfmtFieldAddr_widthEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterM0rfmtFieldAddrwidthMask) >> RegisterM0rfmtFieldAddrwidthShift)
}

// SetAddrwidth The transfer width used for the address. The address phase always transfers 24 bits in total.
func (r *RegisterM0rfmtType) SetAddrwidth(value RegisterM0rfmtFieldAddr_widthEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM0rfmtFieldAddrwidthMask)|(uint32(value)<<RegisterM0rfmtFieldAddrwidthShift))
}

type RegisterM0rfmtFieldSuffix_widthEnumType uint8

const (
	// RegisterM0rfmtFieldSuffixwidthEnumS Single width
	RegisterM0rfmtFieldSuffixwidthEnumS RegisterM0rfmtFieldSuffix_widthEnumType = 0x0

	// RegisterM0rfmtFieldSuffixwidthEnumD Dual width
	RegisterM0rfmtFieldSuffixwidthEnumD RegisterM0rfmtFieldSuffix_widthEnumType = 0x1

	// RegisterM0rfmtFieldSuffixwidthEnumQ Quad width
	RegisterM0rfmtFieldSuffixwidthEnumQ RegisterM0rfmtFieldSuffix_widthEnumType = 0x2

	RegisterM0rfmtFieldSuffixwidthShift = 4
	RegisterM0rfmtFieldSuffixwidthMask  = 0x30
)

// GetSuffixwidth The width used for the post-address command suffix, if any
func (r *RegisterM0rfmtType) GetSuffixwidth() RegisterM0rfmtFieldSuffix_widthEnumType {
	return RegisterM0rfmtFieldSuffix_widthEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterM0rfmtFieldSuffixwidthMask) >> RegisterM0rfmtFieldSuffixwidthShift)
}

// SetSuffixwidth The width used for the post-address command suffix, if any
func (r *RegisterM0rfmtType) SetSuffixwidth(value RegisterM0rfmtFieldSuffix_widthEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM0rfmtFieldSuffixwidthMask)|(uint32(value)<<RegisterM0rfmtFieldSuffixwidthShift))
}

type RegisterM0rfmtFieldDummy_widthEnumType uint8

const (
	// RegisterM0rfmtFieldDummywidthEnumS Single width
	RegisterM0rfmtFieldDummywidthEnumS RegisterM0rfmtFieldDummy_widthEnumType = 0x0

	// RegisterM0rfmtFieldDummywidthEnumD Dual width
	RegisterM0rfmtFieldDummywidthEnumD RegisterM0rfmtFieldDummy_widthEnumType = 0x1

	// RegisterM0rfmtFieldDummywidthEnumQ Quad width
	RegisterM0rfmtFieldDummywidthEnumQ RegisterM0rfmtFieldDummy_widthEnumType = 0x2

	RegisterM0rfmtFieldDummywidthShift = 6
	RegisterM0rfmtFieldDummywidthMask  = 0xc0
)

// GetDummywidth The width used for the dummy phase, if any. If width is single, SD0/MOSI is held asserted low during the dummy phase, and SD1...SD3 are tristated. If width is dual/quad, all IOs are tristated during the dummy phase.
func (r *RegisterM0rfmtType) GetDummywidth() RegisterM0rfmtFieldDummy_widthEnumType {
	return RegisterM0rfmtFieldDummy_widthEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterM0rfmtFieldDummywidthMask) >> RegisterM0rfmtFieldDummywidthShift)
}

// SetDummywidth The width used for the dummy phase, if any. If width is single, SD0/MOSI is held asserted low during the dummy phase, and SD1...SD3 are tristated. If width is dual/quad, all IOs are tristated during the dummy phase.
func (r *RegisterM0rfmtType) SetDummywidth(value RegisterM0rfmtFieldDummy_widthEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM0rfmtFieldDummywidthMask)|(uint32(value)<<RegisterM0rfmtFieldDummywidthShift))
}

type RegisterM0rfmtFieldData_widthEnumType uint8

const (
	// RegisterM0rfmtFieldDatawidthEnumS Single width
	RegisterM0rfmtFieldDatawidthEnumS RegisterM0rfmtFieldData_widthEnumType = 0x0

	// RegisterM0rfmtFieldDatawidthEnumD Dual width
	RegisterM0rfmtFieldDatawidthEnumD RegisterM0rfmtFieldData_widthEnumType = 0x1

	// RegisterM0rfmtFieldDatawidthEnumQ Quad width
	RegisterM0rfmtFieldDatawidthEnumQ RegisterM0rfmtFieldData_widthEnumType = 0x2

	RegisterM0rfmtFieldDatawidthShift = 8
	RegisterM0rfmtFieldDatawidthMask  = 0x300
)

// GetDatawidth The width used for the data transfer
func (r *RegisterM0rfmtType) GetDatawidth() RegisterM0rfmtFieldData_widthEnumType {
	return RegisterM0rfmtFieldData_widthEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterM0rfmtFieldDatawidthMask) >> RegisterM0rfmtFieldDatawidthShift)
}

// SetDatawidth The width used for the data transfer
func (r *RegisterM0rfmtType) SetDatawidth(value RegisterM0rfmtFieldData_widthEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM0rfmtFieldDatawidthMask)|(uint32(value)<<RegisterM0rfmtFieldDatawidthShift))
}

type RegisterM0rfmtFieldPrefix_lenEnumType bool

const (
	// RegisterM0rfmtFieldPrefixlenEnumNone No prefix
	RegisterM0rfmtFieldPrefixlenEnumNone RegisterM0rfmtFieldPrefix_lenEnumType = false

	// RegisterM0rfmtFieldPrefixlenEnum8 8-bit prefix
	RegisterM0rfmtFieldPrefixlenEnum8 RegisterM0rfmtFieldPrefix_lenEnumType = true

	RegisterM0rfmtFieldPrefixlenShift = 12
	RegisterM0rfmtFieldPrefixlenMask  = 0x1000
)

// GetPrefixlen Length of command prefix, in units of 8 bits. (i.e. 2 cycles for quad width, 4 for dual, 8 for single)
func (r *RegisterM0rfmtType) GetPrefixlen() RegisterM0rfmtFieldPrefix_lenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterM0rfmtFieldPrefixlenMask) != 0
}

// SetPrefixlen Length of command prefix, in units of 8 bits. (i.e. 2 cycles for quad width, 4 for dual, 8 for single)
func (r *RegisterM0rfmtType) SetPrefixlen(value RegisterM0rfmtFieldPrefix_lenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterM0rfmtFieldPrefixlenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterM0rfmtFieldPrefixlenMask)
	}
}

type RegisterM0rfmtFieldSuffix_lenEnumType uint8

const (
	// RegisterM0rfmtFieldSuffixlenEnumNone No suffix
	RegisterM0rfmtFieldSuffixlenEnumNone RegisterM0rfmtFieldSuffix_lenEnumType = 0x0

	// RegisterM0rfmtFieldSuffixlenEnum8 8-bit suffix
	RegisterM0rfmtFieldSuffixlenEnum8 RegisterM0rfmtFieldSuffix_lenEnumType = 0x2

	RegisterM0rfmtFieldSuffixlenShift = 14
	RegisterM0rfmtFieldSuffixlenMask  = 0xc000
)

// GetSuffixlen Length of post-address command suffix, in units of 4 bits. (i.e. 1 cycle for quad width, 2 for dual, 4 for single) Only values of 0 and 8 bits are supported.
func (r *RegisterM0rfmtType) GetSuffixlen() RegisterM0rfmtFieldSuffix_lenEnumType {
	return RegisterM0rfmtFieldSuffix_lenEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterM0rfmtFieldSuffixlenMask) >> RegisterM0rfmtFieldSuffixlenShift)
}

// SetSuffixlen Length of post-address command suffix, in units of 4 bits. (i.e. 1 cycle for quad width, 2 for dual, 4 for single) Only values of 0 and 8 bits are supported.
func (r *RegisterM0rfmtType) SetSuffixlen(value RegisterM0rfmtFieldSuffix_lenEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM0rfmtFieldSuffixlenMask)|(uint32(value)<<RegisterM0rfmtFieldSuffixlenShift))
}

type RegisterM0rfmtFieldDummy_lenEnumType uint8

const (
	// RegisterM0rfmtFieldDummylenEnumNone No dummy phase
	RegisterM0rfmtFieldDummylenEnumNone RegisterM0rfmtFieldDummy_lenEnumType = 0x0

	// RegisterM0rfmtFieldDummylenEnum4 4 dummy bits
	RegisterM0rfmtFieldDummylenEnum4 RegisterM0rfmtFieldDummy_lenEnumType = 0x1

	// RegisterM0rfmtFieldDummylenEnum8 8 dummy bits
	RegisterM0rfmtFieldDummylenEnum8 RegisterM0rfmtFieldDummy_lenEnumType = 0x2

	// RegisterM0rfmtFieldDummylenEnum12 12 dummy bits
	RegisterM0rfmtFieldDummylenEnum12 RegisterM0rfmtFieldDummy_lenEnumType = 0x3

	// RegisterM0rfmtFieldDummylenEnum16 16 dummy bits
	RegisterM0rfmtFieldDummylenEnum16 RegisterM0rfmtFieldDummy_lenEnumType = 0x4

	// RegisterM0rfmtFieldDummylenEnum20 20 dummy bits
	RegisterM0rfmtFieldDummylenEnum20 RegisterM0rfmtFieldDummy_lenEnumType = 0x5

	// RegisterM0rfmtFieldDummylenEnum24 24 dummy bits
	RegisterM0rfmtFieldDummylenEnum24 RegisterM0rfmtFieldDummy_lenEnumType = 0x6

	// RegisterM0rfmtFieldDummylenEnum28 28 dummy bits
	RegisterM0rfmtFieldDummylenEnum28 RegisterM0rfmtFieldDummy_lenEnumType = 0x7

	RegisterM0rfmtFieldDummylenShift = 16
	RegisterM0rfmtFieldDummylenMask  = 0x70000
)

// GetDummylen Length of dummy phase between command suffix and data phase, in units of 4 bits. (i.e. 1 cycle for quad width, 2 for dual, 4 for single)
func (r *RegisterM0rfmtType) GetDummylen() RegisterM0rfmtFieldDummy_lenEnumType {
	return RegisterM0rfmtFieldDummy_lenEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterM0rfmtFieldDummylenMask) >> RegisterM0rfmtFieldDummylenShift)
}

// SetDummylen Length of dummy phase between command suffix and data phase, in units of 4 bits. (i.e. 1 cycle for quad width, 2 for dual, 4 for single)
func (r *RegisterM0rfmtType) SetDummylen(value RegisterM0rfmtFieldDummy_lenEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM0rfmtFieldDummylenMask)|(uint32(value)<<RegisterM0rfmtFieldDummylenShift))
}

const (
	RegisterM0rfmtFieldDtrShift = 28
	RegisterM0rfmtFieldDtrMask  = 0x10000000
)

// GetDtr Enable double transfer rate (DTR) for read commands: address, suffix and read data phases are active on both edges of SCK. SDO data is launched centre-aligned on each SCK edge, and SDI data is captured on the SCK edge that follows its launch. DTR is implemented by halving the clock rate; SCK has a period of 2 x CLK_DIV throughout the transfer. The prefix and dummy phases are still single transfer rate. If the suffix is quad-width, it must be 0 or 8 bits in length, to ensure an even number of SCK edges.
func (r *RegisterM0rfmtType) GetDtr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterM0rfmtFieldDtrMask) != 0
}

// SetDtr Enable double transfer rate (DTR) for read commands: address, suffix and read data phases are active on both edges of SCK. SDO data is launched centre-aligned on each SCK edge, and SDI data is captured on the SCK edge that follows its launch. DTR is implemented by halving the clock rate; SCK has a period of 2 x CLK_DIV throughout the transfer. The prefix and dummy phases are still single transfer rate. If the suffix is quad-width, it must be 0 or 8 bits in length, to ensure an even number of SCK edges.
func (r *RegisterM0rfmtType) SetDtr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterM0rfmtFieldDtrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterM0rfmtFieldDtrMask)
	}
}

// RegisterM0rcmdType Command constants used for reads from memory address window 0. The reset value of the M0_RCMD register is configured to support a basic 03h serial read transfer with no additional configuration.
type RegisterM0rcmdType uint32

func (r *RegisterM0rcmdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterM0rcmdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterM0rcmdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterM0rcmdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterM0rcmdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterM0rcmdFieldPrefixShift = 0
	RegisterM0rcmdFieldPrefixMask  = 0xff
)

// GetPrefix The command prefix bits to prepend on each new transfer, if Mx_RFMT_PREFIX_LEN is nonzero.
func (r *RegisterM0rcmdType) GetPrefix() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterM0rcmdFieldPrefixMask) >> RegisterM0rcmdFieldPrefixShift)
}

// SetPrefix The command prefix bits to prepend on each new transfer, if Mx_RFMT_PREFIX_LEN is nonzero.
func (r *RegisterM0rcmdType) SetPrefix(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM0rcmdFieldPrefixMask)|(uint32(value)<<RegisterM0rcmdFieldPrefixShift))
}

const (
	RegisterM0rcmdFieldSuffixShift = 8
	RegisterM0rcmdFieldSuffixMask  = 0xff00
)

// GetSuffix The command suffix bits following the address, if Mx_RFMT_SUFFIX_LEN is nonzero.
func (r *RegisterM0rcmdType) GetSuffix() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterM0rcmdFieldSuffixMask) >> RegisterM0rcmdFieldSuffixShift)
}

// SetSuffix The command suffix bits following the address, if Mx_RFMT_SUFFIX_LEN is nonzero.
func (r *RegisterM0rcmdType) SetSuffix(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM0rcmdFieldSuffixMask)|(uint32(value)<<RegisterM0rcmdFieldSuffixShift))
}

// RegisterM0wfmtType Write transfer format configuration for memory address window 0. Configure the bus width of each transfer phase individually, and configure the length or presence of the command prefix, command suffix and dummy/turnaround transfer phases. Only 24-bit addresses are supported. The reset value of the M0_WFMT register is configured to support a basic 02h serial write transfer. However, writes to this window must first be enabled via the XIP_CTRL_WRITABLE_M0 bit, as XIP memory is read-only by default.
type RegisterM0wfmtType uint32

func (r *RegisterM0wfmtType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterM0wfmtType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterM0wfmtType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterM0wfmtType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterM0wfmtType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterM0wfmtFieldPrefix_widthEnumType uint8

const (
	// RegisterM0wfmtFieldPrefixwidthEnumS Single width
	RegisterM0wfmtFieldPrefixwidthEnumS RegisterM0wfmtFieldPrefix_widthEnumType = 0x0

	// RegisterM0wfmtFieldPrefixwidthEnumD Dual width
	RegisterM0wfmtFieldPrefixwidthEnumD RegisterM0wfmtFieldPrefix_widthEnumType = 0x1

	// RegisterM0wfmtFieldPrefixwidthEnumQ Quad width
	RegisterM0wfmtFieldPrefixwidthEnumQ RegisterM0wfmtFieldPrefix_widthEnumType = 0x2

	RegisterM0wfmtFieldPrefixwidthShift = 0
	RegisterM0wfmtFieldPrefixwidthMask  = 0x3
)

// GetPrefixwidth The transfer width used for the command prefix, if any
func (r *RegisterM0wfmtType) GetPrefixwidth() RegisterM0wfmtFieldPrefix_widthEnumType {
	return RegisterM0wfmtFieldPrefix_widthEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterM0wfmtFieldPrefixwidthMask) >> RegisterM0wfmtFieldPrefixwidthShift)
}

// SetPrefixwidth The transfer width used for the command prefix, if any
func (r *RegisterM0wfmtType) SetPrefixwidth(value RegisterM0wfmtFieldPrefix_widthEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM0wfmtFieldPrefixwidthMask)|(uint32(value)<<RegisterM0wfmtFieldPrefixwidthShift))
}

type RegisterM0wfmtFieldAddr_widthEnumType uint8

const (
	// RegisterM0wfmtFieldAddrwidthEnumS Single width
	RegisterM0wfmtFieldAddrwidthEnumS RegisterM0wfmtFieldAddr_widthEnumType = 0x0

	// RegisterM0wfmtFieldAddrwidthEnumD Dual width
	RegisterM0wfmtFieldAddrwidthEnumD RegisterM0wfmtFieldAddr_widthEnumType = 0x1

	// RegisterM0wfmtFieldAddrwidthEnumQ Quad width
	RegisterM0wfmtFieldAddrwidthEnumQ RegisterM0wfmtFieldAddr_widthEnumType = 0x2

	RegisterM0wfmtFieldAddrwidthShift = 2
	RegisterM0wfmtFieldAddrwidthMask  = 0xc
)

// GetAddrwidth The transfer width used for the address. The address phase always transfers 24 bits in total.
func (r *RegisterM0wfmtType) GetAddrwidth() RegisterM0wfmtFieldAddr_widthEnumType {
	return RegisterM0wfmtFieldAddr_widthEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterM0wfmtFieldAddrwidthMask) >> RegisterM0wfmtFieldAddrwidthShift)
}

// SetAddrwidth The transfer width used for the address. The address phase always transfers 24 bits in total.
func (r *RegisterM0wfmtType) SetAddrwidth(value RegisterM0wfmtFieldAddr_widthEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM0wfmtFieldAddrwidthMask)|(uint32(value)<<RegisterM0wfmtFieldAddrwidthShift))
}

type RegisterM0wfmtFieldSuffix_widthEnumType uint8

const (
	// RegisterM0wfmtFieldSuffixwidthEnumS Single width
	RegisterM0wfmtFieldSuffixwidthEnumS RegisterM0wfmtFieldSuffix_widthEnumType = 0x0

	// RegisterM0wfmtFieldSuffixwidthEnumD Dual width
	RegisterM0wfmtFieldSuffixwidthEnumD RegisterM0wfmtFieldSuffix_widthEnumType = 0x1

	// RegisterM0wfmtFieldSuffixwidthEnumQ Quad width
	RegisterM0wfmtFieldSuffixwidthEnumQ RegisterM0wfmtFieldSuffix_widthEnumType = 0x2

	RegisterM0wfmtFieldSuffixwidthShift = 4
	RegisterM0wfmtFieldSuffixwidthMask  = 0x30
)

// GetSuffixwidth The width used for the post-address command suffix, if any
func (r *RegisterM0wfmtType) GetSuffixwidth() RegisterM0wfmtFieldSuffix_widthEnumType {
	return RegisterM0wfmtFieldSuffix_widthEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterM0wfmtFieldSuffixwidthMask) >> RegisterM0wfmtFieldSuffixwidthShift)
}

// SetSuffixwidth The width used for the post-address command suffix, if any
func (r *RegisterM0wfmtType) SetSuffixwidth(value RegisterM0wfmtFieldSuffix_widthEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM0wfmtFieldSuffixwidthMask)|(uint32(value)<<RegisterM0wfmtFieldSuffixwidthShift))
}

type RegisterM0wfmtFieldDummy_widthEnumType uint8

const (
	// RegisterM0wfmtFieldDummywidthEnumS Single width
	RegisterM0wfmtFieldDummywidthEnumS RegisterM0wfmtFieldDummy_widthEnumType = 0x0

	// RegisterM0wfmtFieldDummywidthEnumD Dual width
	RegisterM0wfmtFieldDummywidthEnumD RegisterM0wfmtFieldDummy_widthEnumType = 0x1

	// RegisterM0wfmtFieldDummywidthEnumQ Quad width
	RegisterM0wfmtFieldDummywidthEnumQ RegisterM0wfmtFieldDummy_widthEnumType = 0x2

	RegisterM0wfmtFieldDummywidthShift = 6
	RegisterM0wfmtFieldDummywidthMask  = 0xc0
)

// GetDummywidth The width used for the dummy phase, if any. If width is single, SD0/MOSI is held asserted low during the dummy phase, and SD1...SD3 are tristated. If width is dual/quad, all IOs are tristated during the dummy phase.
func (r *RegisterM0wfmtType) GetDummywidth() RegisterM0wfmtFieldDummy_widthEnumType {
	return RegisterM0wfmtFieldDummy_widthEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterM0wfmtFieldDummywidthMask) >> RegisterM0wfmtFieldDummywidthShift)
}

// SetDummywidth The width used for the dummy phase, if any. If width is single, SD0/MOSI is held asserted low during the dummy phase, and SD1...SD3 are tristated. If width is dual/quad, all IOs are tristated during the dummy phase.
func (r *RegisterM0wfmtType) SetDummywidth(value RegisterM0wfmtFieldDummy_widthEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM0wfmtFieldDummywidthMask)|(uint32(value)<<RegisterM0wfmtFieldDummywidthShift))
}

type RegisterM0wfmtFieldData_widthEnumType uint8

const (
	// RegisterM0wfmtFieldDatawidthEnumS Single width
	RegisterM0wfmtFieldDatawidthEnumS RegisterM0wfmtFieldData_widthEnumType = 0x0

	// RegisterM0wfmtFieldDatawidthEnumD Dual width
	RegisterM0wfmtFieldDatawidthEnumD RegisterM0wfmtFieldData_widthEnumType = 0x1

	// RegisterM0wfmtFieldDatawidthEnumQ Quad width
	RegisterM0wfmtFieldDatawidthEnumQ RegisterM0wfmtFieldData_widthEnumType = 0x2

	RegisterM0wfmtFieldDatawidthShift = 8
	RegisterM0wfmtFieldDatawidthMask  = 0x300
)

// GetDatawidth The width used for the data transfer
func (r *RegisterM0wfmtType) GetDatawidth() RegisterM0wfmtFieldData_widthEnumType {
	return RegisterM0wfmtFieldData_widthEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterM0wfmtFieldDatawidthMask) >> RegisterM0wfmtFieldDatawidthShift)
}

// SetDatawidth The width used for the data transfer
func (r *RegisterM0wfmtType) SetDatawidth(value RegisterM0wfmtFieldData_widthEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM0wfmtFieldDatawidthMask)|(uint32(value)<<RegisterM0wfmtFieldDatawidthShift))
}

type RegisterM0wfmtFieldPrefix_lenEnumType bool

const (
	// RegisterM0wfmtFieldPrefixlenEnumNone No prefix
	RegisterM0wfmtFieldPrefixlenEnumNone RegisterM0wfmtFieldPrefix_lenEnumType = false

	// RegisterM0wfmtFieldPrefixlenEnum8 8-bit prefix
	RegisterM0wfmtFieldPrefixlenEnum8 RegisterM0wfmtFieldPrefix_lenEnumType = true

	RegisterM0wfmtFieldPrefixlenShift = 12
	RegisterM0wfmtFieldPrefixlenMask  = 0x1000
)

// GetPrefixlen Length of command prefix, in units of 8 bits. (i.e. 2 cycles for quad width, 4 for dual, 8 for single)
func (r *RegisterM0wfmtType) GetPrefixlen() RegisterM0wfmtFieldPrefix_lenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterM0wfmtFieldPrefixlenMask) != 0
}

// SetPrefixlen Length of command prefix, in units of 8 bits. (i.e. 2 cycles for quad width, 4 for dual, 8 for single)
func (r *RegisterM0wfmtType) SetPrefixlen(value RegisterM0wfmtFieldPrefix_lenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterM0wfmtFieldPrefixlenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterM0wfmtFieldPrefixlenMask)
	}
}

type RegisterM0wfmtFieldSuffix_lenEnumType uint8

const (
	// RegisterM0wfmtFieldSuffixlenEnumNone No suffix
	RegisterM0wfmtFieldSuffixlenEnumNone RegisterM0wfmtFieldSuffix_lenEnumType = 0x0

	// RegisterM0wfmtFieldSuffixlenEnum8 8-bit suffix
	RegisterM0wfmtFieldSuffixlenEnum8 RegisterM0wfmtFieldSuffix_lenEnumType = 0x2

	RegisterM0wfmtFieldSuffixlenShift = 14
	RegisterM0wfmtFieldSuffixlenMask  = 0xc000
)

// GetSuffixlen Length of post-address command suffix, in units of 4 bits. (i.e. 1 cycle for quad width, 2 for dual, 4 for single) Only values of 0 and 8 bits are supported.
func (r *RegisterM0wfmtType) GetSuffixlen() RegisterM0wfmtFieldSuffix_lenEnumType {
	return RegisterM0wfmtFieldSuffix_lenEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterM0wfmtFieldSuffixlenMask) >> RegisterM0wfmtFieldSuffixlenShift)
}

// SetSuffixlen Length of post-address command suffix, in units of 4 bits. (i.e. 1 cycle for quad width, 2 for dual, 4 for single) Only values of 0 and 8 bits are supported.
func (r *RegisterM0wfmtType) SetSuffixlen(value RegisterM0wfmtFieldSuffix_lenEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM0wfmtFieldSuffixlenMask)|(uint32(value)<<RegisterM0wfmtFieldSuffixlenShift))
}

type RegisterM0wfmtFieldDummy_lenEnumType uint8

const (
	// RegisterM0wfmtFieldDummylenEnumNone No dummy phase
	RegisterM0wfmtFieldDummylenEnumNone RegisterM0wfmtFieldDummy_lenEnumType = 0x0

	// RegisterM0wfmtFieldDummylenEnum4 4 dummy bits
	RegisterM0wfmtFieldDummylenEnum4 RegisterM0wfmtFieldDummy_lenEnumType = 0x1

	// RegisterM0wfmtFieldDummylenEnum8 8 dummy bits
	RegisterM0wfmtFieldDummylenEnum8 RegisterM0wfmtFieldDummy_lenEnumType = 0x2

	// RegisterM0wfmtFieldDummylenEnum12 12 dummy bits
	RegisterM0wfmtFieldDummylenEnum12 RegisterM0wfmtFieldDummy_lenEnumType = 0x3

	// RegisterM0wfmtFieldDummylenEnum16 16 dummy bits
	RegisterM0wfmtFieldDummylenEnum16 RegisterM0wfmtFieldDummy_lenEnumType = 0x4

	// RegisterM0wfmtFieldDummylenEnum20 20 dummy bits
	RegisterM0wfmtFieldDummylenEnum20 RegisterM0wfmtFieldDummy_lenEnumType = 0x5

	// RegisterM0wfmtFieldDummylenEnum24 24 dummy bits
	RegisterM0wfmtFieldDummylenEnum24 RegisterM0wfmtFieldDummy_lenEnumType = 0x6

	// RegisterM0wfmtFieldDummylenEnum28 28 dummy bits
	RegisterM0wfmtFieldDummylenEnum28 RegisterM0wfmtFieldDummy_lenEnumType = 0x7

	RegisterM0wfmtFieldDummylenShift = 16
	RegisterM0wfmtFieldDummylenMask  = 0x70000
)

// GetDummylen Length of dummy phase between command suffix and data phase, in units of 4 bits. (i.e. 1 cycle for quad width, 2 for dual, 4 for single)
func (r *RegisterM0wfmtType) GetDummylen() RegisterM0wfmtFieldDummy_lenEnumType {
	return RegisterM0wfmtFieldDummy_lenEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterM0wfmtFieldDummylenMask) >> RegisterM0wfmtFieldDummylenShift)
}

// SetDummylen Length of dummy phase between command suffix and data phase, in units of 4 bits. (i.e. 1 cycle for quad width, 2 for dual, 4 for single)
func (r *RegisterM0wfmtType) SetDummylen(value RegisterM0wfmtFieldDummy_lenEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM0wfmtFieldDummylenMask)|(uint32(value)<<RegisterM0wfmtFieldDummylenShift))
}

const (
	RegisterM0wfmtFieldDtrShift = 28
	RegisterM0wfmtFieldDtrMask  = 0x10000000
)

// GetDtr Enable double transfer rate (DTR) for write commands: address, suffix and write data phases are active on both edges of SCK. SDO data is launched centre-aligned on each SCK edge, and SDI data is captured on the SCK edge that follows its launch. DTR is implemented by halving the clock rate; SCK has a period of 2 x CLK_DIV throughout the transfer. The prefix and dummy phases are still single transfer rate. If the suffix is quad-width, it must be 0 or 8 bits in length, to ensure an even number of SCK edges.
func (r *RegisterM0wfmtType) GetDtr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterM0wfmtFieldDtrMask) != 0
}

// SetDtr Enable double transfer rate (DTR) for write commands: address, suffix and write data phases are active on both edges of SCK. SDO data is launched centre-aligned on each SCK edge, and SDI data is captured on the SCK edge that follows its launch. DTR is implemented by halving the clock rate; SCK has a period of 2 x CLK_DIV throughout the transfer. The prefix and dummy phases are still single transfer rate. If the suffix is quad-width, it must be 0 or 8 bits in length, to ensure an even number of SCK edges.
func (r *RegisterM0wfmtType) SetDtr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterM0wfmtFieldDtrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterM0wfmtFieldDtrMask)
	}
}

// RegisterM0wcmdType Command constants used for writes to memory address window 0. The reset value of the M0_WCMD register is configured to support a basic 02h serial write transfer with no additional configuration.
type RegisterM0wcmdType uint32

func (r *RegisterM0wcmdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterM0wcmdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterM0wcmdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterM0wcmdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterM0wcmdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterM0wcmdFieldPrefixShift = 0
	RegisterM0wcmdFieldPrefixMask  = 0xff
)

// GetPrefix The command prefix bits to prepend on each new transfer, if Mx_WFMT_PREFIX_LEN is nonzero.
func (r *RegisterM0wcmdType) GetPrefix() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterM0wcmdFieldPrefixMask) >> RegisterM0wcmdFieldPrefixShift)
}

// SetPrefix The command prefix bits to prepend on each new transfer, if Mx_WFMT_PREFIX_LEN is nonzero.
func (r *RegisterM0wcmdType) SetPrefix(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM0wcmdFieldPrefixMask)|(uint32(value)<<RegisterM0wcmdFieldPrefixShift))
}

const (
	RegisterM0wcmdFieldSuffixShift = 8
	RegisterM0wcmdFieldSuffixMask  = 0xff00
)

// GetSuffix The command suffix bits following the address, if Mx_WFMT_SUFFIX_LEN is nonzero.
func (r *RegisterM0wcmdType) GetSuffix() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterM0wcmdFieldSuffixMask) >> RegisterM0wcmdFieldSuffixShift)
}

// SetSuffix The command suffix bits following the address, if Mx_WFMT_SUFFIX_LEN is nonzero.
func (r *RegisterM0wcmdType) SetSuffix(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM0wcmdFieldSuffixMask)|(uint32(value)<<RegisterM0wcmdFieldSuffixShift))
}

// RegisterM1timingType Timing configuration register for memory address window 1.
type RegisterM1timingType uint32

func (r *RegisterM1timingType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterM1timingType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterM1timingType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterM1timingType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterM1timingType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterM1timingFieldClkdivShift = 0
	RegisterM1timingFieldClkdivMask  = 0xff
)

// GetClkdiv Clock divisor. Odd and even divisors are supported. Defines the SCK clock period in units of 1 system clock cycle. Divisors 1..255 are encoded directly, and a divisor of 256 is encoded with a value of CLKDIV=0. The clock divisor can be changed on-the-fly, even when the QMI is currently accessing memory in this address window. All other parameters must only be changed when the QMI is idle. If software is increasing CLKDIV in anticipation of an increase in the system clock frequency, a dummy access to either memory window (and appropriate processor barriers/fences) must be inserted after the Mx_TIMING write to ensure the SCK divisor change is in effect _before_ the system clock is changed.
func (r *RegisterM1timingType) GetClkdiv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterM1timingFieldClkdivMask) >> RegisterM1timingFieldClkdivShift)
}

// SetClkdiv Clock divisor. Odd and even divisors are supported. Defines the SCK clock period in units of 1 system clock cycle. Divisors 1..255 are encoded directly, and a divisor of 256 is encoded with a value of CLKDIV=0. The clock divisor can be changed on-the-fly, even when the QMI is currently accessing memory in this address window. All other parameters must only be changed when the QMI is idle. If software is increasing CLKDIV in anticipation of an increase in the system clock frequency, a dummy access to either memory window (and appropriate processor barriers/fences) must be inserted after the Mx_TIMING write to ensure the SCK divisor change is in effect _before_ the system clock is changed.
func (r *RegisterM1timingType) SetClkdiv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM1timingFieldClkdivMask)|(uint32(value)<<RegisterM1timingFieldClkdivShift))
}

const (
	RegisterM1timingFieldRxdelayShift = 8
	RegisterM1timingFieldRxdelayMask  = 0x700
)

// GetRxdelay Delay the read data sample timing, in units of one half of a system clock cycle. (Not necessarily half of an SCK cycle.) An RXDELAY of 0 means the sample is captured at the SDI input registers simultaneously with the rising edge of SCK launched from the SCK output register. At higher SCK frequencies, RXDELAY may need to be increased to account for the round trip delay of the pads, and the clock-to-Q delay of the QSPI memory device.
func (r *RegisterM1timingType) GetRxdelay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterM1timingFieldRxdelayMask) >> RegisterM1timingFieldRxdelayShift)
}

// SetRxdelay Delay the read data sample timing, in units of one half of a system clock cycle. (Not necessarily half of an SCK cycle.) An RXDELAY of 0 means the sample is captured at the SDI input registers simultaneously with the rising edge of SCK launched from the SCK output register. At higher SCK frequencies, RXDELAY may need to be increased to account for the round trip delay of the pads, and the clock-to-Q delay of the QSPI memory device.
func (r *RegisterM1timingType) SetRxdelay(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM1timingFieldRxdelayMask)|(uint32(value)<<RegisterM1timingFieldRxdelayShift))
}

const (
	RegisterM1timingFieldMindeselectShift = 12
	RegisterM1timingFieldMindeselectMask  = 0x1f000
)

// GetMindeselect After this window's chip select is deasserted, it remains deasserted for half an SCK cycle (rounded up to an integer number of system clock cycles), plus MIN_DESELECT additional system clock cycles, before the QMI reasserts either chip select pin. Nonzero values may be required for PSRAM devices which enforce a longer minimum CS deselect time, so that they can perform internal DRAM refresh cycles whilst deselected.
func (r *RegisterM1timingType) GetMindeselect() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterM1timingFieldMindeselectMask) >> RegisterM1timingFieldMindeselectShift)
}

// SetMindeselect After this window's chip select is deasserted, it remains deasserted for half an SCK cycle (rounded up to an integer number of system clock cycles), plus MIN_DESELECT additional system clock cycles, before the QMI reasserts either chip select pin. Nonzero values may be required for PSRAM devices which enforce a longer minimum CS deselect time, so that they can perform internal DRAM refresh cycles whilst deselected.
func (r *RegisterM1timingType) SetMindeselect(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM1timingFieldMindeselectMask)|(uint32(value)<<RegisterM1timingFieldMindeselectShift))
}

const (
	RegisterM1timingFieldMaxselectShift = 17
	RegisterM1timingFieldMaxselectMask  = 0x7e0000
)

// GetMaxselect Enforce a maximum assertion duration for this window's chip select, in units of 64 system clock cycles. If 0, the QMI is permitted to keep the chip select asserted indefinitely when servicing sequential memory accesses (see COOLDOWN). This feature is required to meet timing constraints of PSRAM devices, which specify a maximum chip select assertion so they can perform DRAM refresh cycles. See also MIN_DESELECT, which can enforce a minimum deselect time. If a memory access is in progress at the time MAX_SELECT is reached, the QMI will wait for the access to complete before deasserting the chip select. This additional time must be accounted for to calculate a safe MAX_SELECT value. In the worst case, this may be a fully-formed serial transfer, including command prefix and address, with a data payload as large as one cache line.
func (r *RegisterM1timingType) GetMaxselect() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterM1timingFieldMaxselectMask) >> RegisterM1timingFieldMaxselectShift)
}

// SetMaxselect Enforce a maximum assertion duration for this window's chip select, in units of 64 system clock cycles. If 0, the QMI is permitted to keep the chip select asserted indefinitely when servicing sequential memory accesses (see COOLDOWN). This feature is required to meet timing constraints of PSRAM devices, which specify a maximum chip select assertion so they can perform DRAM refresh cycles. See also MIN_DESELECT, which can enforce a minimum deselect time. If a memory access is in progress at the time MAX_SELECT is reached, the QMI will wait for the access to complete before deasserting the chip select. This additional time must be accounted for to calculate a safe MAX_SELECT value. In the worst case, this may be a fully-formed serial transfer, including command prefix and address, with a data payload as large as one cache line.
func (r *RegisterM1timingType) SetMaxselect(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM1timingFieldMaxselectMask)|(uint32(value)<<RegisterM1timingFieldMaxselectShift))
}

const (
	RegisterM1timingFieldSelectholdShift = 23
	RegisterM1timingFieldSelectholdMask  = 0x1800000
)

// GetSelecthold Add up to three additional system clock cycles of active hold between the last falling edge of SCK and the deassertion of this window's chip select. The default hold time is one system clock cycle. Note that flash datasheets usually give chip select active hold time from the last *rising* edge of SCK, and so even zero hold from the last falling edge would be safe. Note that this is a minimum hold time guaranteed by the QMI: the actual chip select active hold may be slightly longer for read transfers with low clock divisors and/or high sample delays. Specifically, if the point two cycles after the last RX data sample is later than the last SCK falling edge, then the hold time is measured from *this* point. Note also that, in case the final SCK pulse is masked to save energy (true for non-DTR reads when COOLDOWN is disabled or PAGE_BREAK is reached), all of QMI's timing logic behaves as though the clock pulse were still present. The SELECT_HOLD time is applied from the point where the last SCK falling edge would be if the clock pulse were not masked.
func (r *RegisterM1timingType) GetSelecthold() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterM1timingFieldSelectholdMask) >> RegisterM1timingFieldSelectholdShift)
}

// SetSelecthold Add up to three additional system clock cycles of active hold between the last falling edge of SCK and the deassertion of this window's chip select. The default hold time is one system clock cycle. Note that flash datasheets usually give chip select active hold time from the last *rising* edge of SCK, and so even zero hold from the last falling edge would be safe. Note that this is a minimum hold time guaranteed by the QMI: the actual chip select active hold may be slightly longer for read transfers with low clock divisors and/or high sample delays. Specifically, if the point two cycles after the last RX data sample is later than the last SCK falling edge, then the hold time is measured from *this* point. Note also that, in case the final SCK pulse is masked to save energy (true for non-DTR reads when COOLDOWN is disabled or PAGE_BREAK is reached), all of QMI's timing logic behaves as though the clock pulse were still present. The SELECT_HOLD time is applied from the point where the last SCK falling edge would be if the clock pulse were not masked.
func (r *RegisterM1timingType) SetSelecthold(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM1timingFieldSelectholdMask)|(uint32(value)<<RegisterM1timingFieldSelectholdShift))
}

const (
	RegisterM1timingFieldSelectsetupShift = 25
	RegisterM1timingFieldSelectsetupMask  = 0x2000000
)

// GetSelectsetup Add up to one additional system clock cycle of setup between chip select assertion and the first rising edge of SCK. The default setup time is one half SCK period, which is usually sufficient except for very high SCK frequencies with some flash devices.
func (r *RegisterM1timingType) GetSelectsetup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterM1timingFieldSelectsetupMask) != 0
}

// SetSelectsetup Add up to one additional system clock cycle of setup between chip select assertion and the first rising edge of SCK. The default setup time is one half SCK period, which is usually sufficient except for very high SCK frequencies with some flash devices.
func (r *RegisterM1timingType) SetSelectsetup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterM1timingFieldSelectsetupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterM1timingFieldSelectsetupMask)
	}
}

type RegisterM1timingFieldPagebreakEnumType uint8

const (
	// RegisterM1timingFieldPagebreakEnumNone No page boundary is enforced
	RegisterM1timingFieldPagebreakEnumNone RegisterM1timingFieldPagebreakEnumType = 0x0

	// RegisterM1timingFieldPagebreakEnum256 Break bursts crossing a 256-byte page boundary
	RegisterM1timingFieldPagebreakEnum256 RegisterM1timingFieldPagebreakEnumType = 0x1

	// RegisterM1timingFieldPagebreakEnum1024 Break bursts crossing a 1024-byte quad-page boundary
	RegisterM1timingFieldPagebreakEnum1024 RegisterM1timingFieldPagebreakEnumType = 0x2

	// RegisterM1timingFieldPagebreakEnum4096 Break bursts crossing a 4096-byte sector boundary
	RegisterM1timingFieldPagebreakEnum4096 RegisterM1timingFieldPagebreakEnumType = 0x3

	RegisterM1timingFieldPagebreakShift = 28
	RegisterM1timingFieldPagebreakMask  = 0x30000000
)

// GetPagebreak When page break is enabled, chip select will automatically deassert when crossing certain power-of-2-aligned address boundaries. The next access will always begin a new read/write SPI burst, even if the address of the next access follows in sequence with the last access before the page boundary. Some flash and PSRAM devices forbid crossing page boundaries with a single read/write transfer, or restrict the operating frequency for transfers that do cross page a boundary. This option allows the QMI to safely support those devices. This field has no effect when COOLDOWN is disabled.
func (r *RegisterM1timingType) GetPagebreak() RegisterM1timingFieldPagebreakEnumType {
	return RegisterM1timingFieldPagebreakEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterM1timingFieldPagebreakMask) >> RegisterM1timingFieldPagebreakShift)
}

// SetPagebreak When page break is enabled, chip select will automatically deassert when crossing certain power-of-2-aligned address boundaries. The next access will always begin a new read/write SPI burst, even if the address of the next access follows in sequence with the last access before the page boundary. Some flash and PSRAM devices forbid crossing page boundaries with a single read/write transfer, or restrict the operating frequency for transfers that do cross page a boundary. This option allows the QMI to safely support those devices. This field has no effect when COOLDOWN is disabled.
func (r *RegisterM1timingType) SetPagebreak(value RegisterM1timingFieldPagebreakEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM1timingFieldPagebreakMask)|(uint32(value)<<RegisterM1timingFieldPagebreakShift))
}

const (
	RegisterM1timingFieldCooldownShift = 30
	RegisterM1timingFieldCooldownMask  = 0xc0000000
)

// GetCooldown Chip select cooldown period. When a memory transfer finishes, the chip select remains asserted for 64 x COOLDOWN system clock cycles, plus half an SCK clock period (rounded up for odd SCK divisors). After this cooldown expires, the chip select is always deasserted to save power. If the next memory access arrives within the cooldown period, the QMI may be able to append more SCK cycles to the currently ongoing SPI transfer, rather than starting a new transfer. This reduces access latency and increases bus throughput. Specifically, the next access must be in the same direction (read/write), access the same memory window (chip select 0/1), and follow sequentially the address of the last transfer. If any of these are false, the new access will first deassert the chip select, then begin a new transfer. If COOLDOWN is 0, the address alignment configured by PAGEBREAK has been reached, or the total chip select assertion limit MAX_SELECT has been reached, the cooldown period is skipped, and the chip select will always be deasserted one half SCK period after the transfer finishes.
func (r *RegisterM1timingType) GetCooldown() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterM1timingFieldCooldownMask) >> RegisterM1timingFieldCooldownShift)
}

// SetCooldown Chip select cooldown period. When a memory transfer finishes, the chip select remains asserted for 64 x COOLDOWN system clock cycles, plus half an SCK clock period (rounded up for odd SCK divisors). After this cooldown expires, the chip select is always deasserted to save power. If the next memory access arrives within the cooldown period, the QMI may be able to append more SCK cycles to the currently ongoing SPI transfer, rather than starting a new transfer. This reduces access latency and increases bus throughput. Specifically, the next access must be in the same direction (read/write), access the same memory window (chip select 0/1), and follow sequentially the address of the last transfer. If any of these are false, the new access will first deassert the chip select, then begin a new transfer. If COOLDOWN is 0, the address alignment configured by PAGEBREAK has been reached, or the total chip select assertion limit MAX_SELECT has been reached, the cooldown period is skipped, and the chip select will always be deasserted one half SCK period after the transfer finishes.
func (r *RegisterM1timingType) SetCooldown(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM1timingFieldCooldownMask)|(uint32(value)<<RegisterM1timingFieldCooldownShift))
}

// RegisterM1rfmtType Read transfer format configuration for memory address window 1. Configure the bus width of each transfer phase individually, and configure the length or presence of the command prefix, command suffix and dummy/turnaround transfer phases. Only 24-bit addresses are supported. The reset value of the M1_RFMT register is configured to support a basic 03h serial read transfer with no additional configuration.
type RegisterM1rfmtType uint32

func (r *RegisterM1rfmtType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterM1rfmtType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterM1rfmtType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterM1rfmtType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterM1rfmtType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterM1rfmtFieldPrefix_widthEnumType uint8

const (
	// RegisterM1rfmtFieldPrefixwidthEnumS Single width
	RegisterM1rfmtFieldPrefixwidthEnumS RegisterM1rfmtFieldPrefix_widthEnumType = 0x0

	// RegisterM1rfmtFieldPrefixwidthEnumD Dual width
	RegisterM1rfmtFieldPrefixwidthEnumD RegisterM1rfmtFieldPrefix_widthEnumType = 0x1

	// RegisterM1rfmtFieldPrefixwidthEnumQ Quad width
	RegisterM1rfmtFieldPrefixwidthEnumQ RegisterM1rfmtFieldPrefix_widthEnumType = 0x2

	RegisterM1rfmtFieldPrefixwidthShift = 0
	RegisterM1rfmtFieldPrefixwidthMask  = 0x3
)

// GetPrefixwidth The transfer width used for the command prefix, if any
func (r *RegisterM1rfmtType) GetPrefixwidth() RegisterM1rfmtFieldPrefix_widthEnumType {
	return RegisterM1rfmtFieldPrefix_widthEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterM1rfmtFieldPrefixwidthMask) >> RegisterM1rfmtFieldPrefixwidthShift)
}

// SetPrefixwidth The transfer width used for the command prefix, if any
func (r *RegisterM1rfmtType) SetPrefixwidth(value RegisterM1rfmtFieldPrefix_widthEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM1rfmtFieldPrefixwidthMask)|(uint32(value)<<RegisterM1rfmtFieldPrefixwidthShift))
}

type RegisterM1rfmtFieldAddr_widthEnumType uint8

const (
	// RegisterM1rfmtFieldAddrwidthEnumS Single width
	RegisterM1rfmtFieldAddrwidthEnumS RegisterM1rfmtFieldAddr_widthEnumType = 0x0

	// RegisterM1rfmtFieldAddrwidthEnumD Dual width
	RegisterM1rfmtFieldAddrwidthEnumD RegisterM1rfmtFieldAddr_widthEnumType = 0x1

	// RegisterM1rfmtFieldAddrwidthEnumQ Quad width
	RegisterM1rfmtFieldAddrwidthEnumQ RegisterM1rfmtFieldAddr_widthEnumType = 0x2

	RegisterM1rfmtFieldAddrwidthShift = 2
	RegisterM1rfmtFieldAddrwidthMask  = 0xc
)

// GetAddrwidth The transfer width used for the address. The address phase always transfers 24 bits in total.
func (r *RegisterM1rfmtType) GetAddrwidth() RegisterM1rfmtFieldAddr_widthEnumType {
	return RegisterM1rfmtFieldAddr_widthEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterM1rfmtFieldAddrwidthMask) >> RegisterM1rfmtFieldAddrwidthShift)
}

// SetAddrwidth The transfer width used for the address. The address phase always transfers 24 bits in total.
func (r *RegisterM1rfmtType) SetAddrwidth(value RegisterM1rfmtFieldAddr_widthEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM1rfmtFieldAddrwidthMask)|(uint32(value)<<RegisterM1rfmtFieldAddrwidthShift))
}

type RegisterM1rfmtFieldSuffix_widthEnumType uint8

const (
	// RegisterM1rfmtFieldSuffixwidthEnumS Single width
	RegisterM1rfmtFieldSuffixwidthEnumS RegisterM1rfmtFieldSuffix_widthEnumType = 0x0

	// RegisterM1rfmtFieldSuffixwidthEnumD Dual width
	RegisterM1rfmtFieldSuffixwidthEnumD RegisterM1rfmtFieldSuffix_widthEnumType = 0x1

	// RegisterM1rfmtFieldSuffixwidthEnumQ Quad width
	RegisterM1rfmtFieldSuffixwidthEnumQ RegisterM1rfmtFieldSuffix_widthEnumType = 0x2

	RegisterM1rfmtFieldSuffixwidthShift = 4
	RegisterM1rfmtFieldSuffixwidthMask  = 0x30
)

// GetSuffixwidth The width used for the post-address command suffix, if any
func (r *RegisterM1rfmtType) GetSuffixwidth() RegisterM1rfmtFieldSuffix_widthEnumType {
	return RegisterM1rfmtFieldSuffix_widthEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterM1rfmtFieldSuffixwidthMask) >> RegisterM1rfmtFieldSuffixwidthShift)
}

// SetSuffixwidth The width used for the post-address command suffix, if any
func (r *RegisterM1rfmtType) SetSuffixwidth(value RegisterM1rfmtFieldSuffix_widthEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM1rfmtFieldSuffixwidthMask)|(uint32(value)<<RegisterM1rfmtFieldSuffixwidthShift))
}

type RegisterM1rfmtFieldDummy_widthEnumType uint8

const (
	// RegisterM1rfmtFieldDummywidthEnumS Single width
	RegisterM1rfmtFieldDummywidthEnumS RegisterM1rfmtFieldDummy_widthEnumType = 0x0

	// RegisterM1rfmtFieldDummywidthEnumD Dual width
	RegisterM1rfmtFieldDummywidthEnumD RegisterM1rfmtFieldDummy_widthEnumType = 0x1

	// RegisterM1rfmtFieldDummywidthEnumQ Quad width
	RegisterM1rfmtFieldDummywidthEnumQ RegisterM1rfmtFieldDummy_widthEnumType = 0x2

	RegisterM1rfmtFieldDummywidthShift = 6
	RegisterM1rfmtFieldDummywidthMask  = 0xc0
)

// GetDummywidth The width used for the dummy phase, if any. If width is single, SD0/MOSI is held asserted low during the dummy phase, and SD1...SD3 are tristated. If width is dual/quad, all IOs are tristated during the dummy phase.
func (r *RegisterM1rfmtType) GetDummywidth() RegisterM1rfmtFieldDummy_widthEnumType {
	return RegisterM1rfmtFieldDummy_widthEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterM1rfmtFieldDummywidthMask) >> RegisterM1rfmtFieldDummywidthShift)
}

// SetDummywidth The width used for the dummy phase, if any. If width is single, SD0/MOSI is held asserted low during the dummy phase, and SD1...SD3 are tristated. If width is dual/quad, all IOs are tristated during the dummy phase.
func (r *RegisterM1rfmtType) SetDummywidth(value RegisterM1rfmtFieldDummy_widthEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM1rfmtFieldDummywidthMask)|(uint32(value)<<RegisterM1rfmtFieldDummywidthShift))
}

type RegisterM1rfmtFieldData_widthEnumType uint8

const (
	// RegisterM1rfmtFieldDatawidthEnumS Single width
	RegisterM1rfmtFieldDatawidthEnumS RegisterM1rfmtFieldData_widthEnumType = 0x0

	// RegisterM1rfmtFieldDatawidthEnumD Dual width
	RegisterM1rfmtFieldDatawidthEnumD RegisterM1rfmtFieldData_widthEnumType = 0x1

	// RegisterM1rfmtFieldDatawidthEnumQ Quad width
	RegisterM1rfmtFieldDatawidthEnumQ RegisterM1rfmtFieldData_widthEnumType = 0x2

	RegisterM1rfmtFieldDatawidthShift = 8
	RegisterM1rfmtFieldDatawidthMask  = 0x300
)

// GetDatawidth The width used for the data transfer
func (r *RegisterM1rfmtType) GetDatawidth() RegisterM1rfmtFieldData_widthEnumType {
	return RegisterM1rfmtFieldData_widthEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterM1rfmtFieldDatawidthMask) >> RegisterM1rfmtFieldDatawidthShift)
}

// SetDatawidth The width used for the data transfer
func (r *RegisterM1rfmtType) SetDatawidth(value RegisterM1rfmtFieldData_widthEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM1rfmtFieldDatawidthMask)|(uint32(value)<<RegisterM1rfmtFieldDatawidthShift))
}

type RegisterM1rfmtFieldPrefix_lenEnumType bool

const (
	// RegisterM1rfmtFieldPrefixlenEnumNone No prefix
	RegisterM1rfmtFieldPrefixlenEnumNone RegisterM1rfmtFieldPrefix_lenEnumType = false

	// RegisterM1rfmtFieldPrefixlenEnum8 8-bit prefix
	RegisterM1rfmtFieldPrefixlenEnum8 RegisterM1rfmtFieldPrefix_lenEnumType = true

	RegisterM1rfmtFieldPrefixlenShift = 12
	RegisterM1rfmtFieldPrefixlenMask  = 0x1000
)

// GetPrefixlen Length of command prefix, in units of 8 bits. (i.e. 2 cycles for quad width, 4 for dual, 8 for single)
func (r *RegisterM1rfmtType) GetPrefixlen() RegisterM1rfmtFieldPrefix_lenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterM1rfmtFieldPrefixlenMask) != 0
}

// SetPrefixlen Length of command prefix, in units of 8 bits. (i.e. 2 cycles for quad width, 4 for dual, 8 for single)
func (r *RegisterM1rfmtType) SetPrefixlen(value RegisterM1rfmtFieldPrefix_lenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterM1rfmtFieldPrefixlenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterM1rfmtFieldPrefixlenMask)
	}
}

type RegisterM1rfmtFieldSuffix_lenEnumType uint8

const (
	// RegisterM1rfmtFieldSuffixlenEnumNone No suffix
	RegisterM1rfmtFieldSuffixlenEnumNone RegisterM1rfmtFieldSuffix_lenEnumType = 0x0

	// RegisterM1rfmtFieldSuffixlenEnum8 8-bit suffix
	RegisterM1rfmtFieldSuffixlenEnum8 RegisterM1rfmtFieldSuffix_lenEnumType = 0x2

	RegisterM1rfmtFieldSuffixlenShift = 14
	RegisterM1rfmtFieldSuffixlenMask  = 0xc000
)

// GetSuffixlen Length of post-address command suffix, in units of 4 bits. (i.e. 1 cycle for quad width, 2 for dual, 4 for single) Only values of 0 and 8 bits are supported.
func (r *RegisterM1rfmtType) GetSuffixlen() RegisterM1rfmtFieldSuffix_lenEnumType {
	return RegisterM1rfmtFieldSuffix_lenEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterM1rfmtFieldSuffixlenMask) >> RegisterM1rfmtFieldSuffixlenShift)
}

// SetSuffixlen Length of post-address command suffix, in units of 4 bits. (i.e. 1 cycle for quad width, 2 for dual, 4 for single) Only values of 0 and 8 bits are supported.
func (r *RegisterM1rfmtType) SetSuffixlen(value RegisterM1rfmtFieldSuffix_lenEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM1rfmtFieldSuffixlenMask)|(uint32(value)<<RegisterM1rfmtFieldSuffixlenShift))
}

type RegisterM1rfmtFieldDummy_lenEnumType uint8

const (
	// RegisterM1rfmtFieldDummylenEnumNone No dummy phase
	RegisterM1rfmtFieldDummylenEnumNone RegisterM1rfmtFieldDummy_lenEnumType = 0x0

	// RegisterM1rfmtFieldDummylenEnum4 4 dummy bits
	RegisterM1rfmtFieldDummylenEnum4 RegisterM1rfmtFieldDummy_lenEnumType = 0x1

	// RegisterM1rfmtFieldDummylenEnum8 8 dummy bits
	RegisterM1rfmtFieldDummylenEnum8 RegisterM1rfmtFieldDummy_lenEnumType = 0x2

	// RegisterM1rfmtFieldDummylenEnum12 12 dummy bits
	RegisterM1rfmtFieldDummylenEnum12 RegisterM1rfmtFieldDummy_lenEnumType = 0x3

	// RegisterM1rfmtFieldDummylenEnum16 16 dummy bits
	RegisterM1rfmtFieldDummylenEnum16 RegisterM1rfmtFieldDummy_lenEnumType = 0x4

	// RegisterM1rfmtFieldDummylenEnum20 20 dummy bits
	RegisterM1rfmtFieldDummylenEnum20 RegisterM1rfmtFieldDummy_lenEnumType = 0x5

	// RegisterM1rfmtFieldDummylenEnum24 24 dummy bits
	RegisterM1rfmtFieldDummylenEnum24 RegisterM1rfmtFieldDummy_lenEnumType = 0x6

	// RegisterM1rfmtFieldDummylenEnum28 28 dummy bits
	RegisterM1rfmtFieldDummylenEnum28 RegisterM1rfmtFieldDummy_lenEnumType = 0x7

	RegisterM1rfmtFieldDummylenShift = 16
	RegisterM1rfmtFieldDummylenMask  = 0x70000
)

// GetDummylen Length of dummy phase between command suffix and data phase, in units of 4 bits. (i.e. 1 cycle for quad width, 2 for dual, 4 for single)
func (r *RegisterM1rfmtType) GetDummylen() RegisterM1rfmtFieldDummy_lenEnumType {
	return RegisterM1rfmtFieldDummy_lenEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterM1rfmtFieldDummylenMask) >> RegisterM1rfmtFieldDummylenShift)
}

// SetDummylen Length of dummy phase between command suffix and data phase, in units of 4 bits. (i.e. 1 cycle for quad width, 2 for dual, 4 for single)
func (r *RegisterM1rfmtType) SetDummylen(value RegisterM1rfmtFieldDummy_lenEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM1rfmtFieldDummylenMask)|(uint32(value)<<RegisterM1rfmtFieldDummylenShift))
}

const (
	RegisterM1rfmtFieldDtrShift = 28
	RegisterM1rfmtFieldDtrMask  = 0x10000000
)

// GetDtr Enable double transfer rate (DTR) for read commands: address, suffix and read data phases are active on both edges of SCK. SDO data is launched centre-aligned on each SCK edge, and SDI data is captured on the SCK edge that follows its launch. DTR is implemented by halving the clock rate; SCK has a period of 2 x CLK_DIV throughout the transfer. The prefix and dummy phases are still single transfer rate. If the suffix is quad-width, it must be 0 or 8 bits in length, to ensure an even number of SCK edges.
func (r *RegisterM1rfmtType) GetDtr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterM1rfmtFieldDtrMask) != 0
}

// SetDtr Enable double transfer rate (DTR) for read commands: address, suffix and read data phases are active on both edges of SCK. SDO data is launched centre-aligned on each SCK edge, and SDI data is captured on the SCK edge that follows its launch. DTR is implemented by halving the clock rate; SCK has a period of 2 x CLK_DIV throughout the transfer. The prefix and dummy phases are still single transfer rate. If the suffix is quad-width, it must be 0 or 8 bits in length, to ensure an even number of SCK edges.
func (r *RegisterM1rfmtType) SetDtr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterM1rfmtFieldDtrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterM1rfmtFieldDtrMask)
	}
}

// RegisterM1rcmdType Command constants used for reads from memory address window 1. The reset value of the M1_RCMD register is configured to support a basic 03h serial read transfer with no additional configuration.
type RegisterM1rcmdType uint32

func (r *RegisterM1rcmdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterM1rcmdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterM1rcmdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterM1rcmdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterM1rcmdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterM1rcmdFieldPrefixShift = 0
	RegisterM1rcmdFieldPrefixMask  = 0xff
)

// GetPrefix The command prefix bits to prepend on each new transfer, if Mx_RFMT_PREFIX_LEN is nonzero.
func (r *RegisterM1rcmdType) GetPrefix() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterM1rcmdFieldPrefixMask) >> RegisterM1rcmdFieldPrefixShift)
}

// SetPrefix The command prefix bits to prepend on each new transfer, if Mx_RFMT_PREFIX_LEN is nonzero.
func (r *RegisterM1rcmdType) SetPrefix(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM1rcmdFieldPrefixMask)|(uint32(value)<<RegisterM1rcmdFieldPrefixShift))
}

const (
	RegisterM1rcmdFieldSuffixShift = 8
	RegisterM1rcmdFieldSuffixMask  = 0xff00
)

// GetSuffix The command suffix bits following the address, if Mx_RFMT_SUFFIX_LEN is nonzero.
func (r *RegisterM1rcmdType) GetSuffix() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterM1rcmdFieldSuffixMask) >> RegisterM1rcmdFieldSuffixShift)
}

// SetSuffix The command suffix bits following the address, if Mx_RFMT_SUFFIX_LEN is nonzero.
func (r *RegisterM1rcmdType) SetSuffix(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM1rcmdFieldSuffixMask)|(uint32(value)<<RegisterM1rcmdFieldSuffixShift))
}

// RegisterM1wfmtType Write transfer format configuration for memory address window 1. Configure the bus width of each transfer phase individually, and configure the length or presence of the command prefix, command suffix and dummy/turnaround transfer phases. Only 24-bit addresses are supported. The reset value of the M1_WFMT register is configured to support a basic 02h serial write transfer. However, writes to this window must first be enabled via the XIP_CTRL_WRITABLE_M1 bit, as XIP memory is read-only by default.
type RegisterM1wfmtType uint32

func (r *RegisterM1wfmtType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterM1wfmtType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterM1wfmtType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterM1wfmtType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterM1wfmtType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterM1wfmtFieldPrefix_widthEnumType uint8

const (
	// RegisterM1wfmtFieldPrefixwidthEnumS Single width
	RegisterM1wfmtFieldPrefixwidthEnumS RegisterM1wfmtFieldPrefix_widthEnumType = 0x0

	// RegisterM1wfmtFieldPrefixwidthEnumD Dual width
	RegisterM1wfmtFieldPrefixwidthEnumD RegisterM1wfmtFieldPrefix_widthEnumType = 0x1

	// RegisterM1wfmtFieldPrefixwidthEnumQ Quad width
	RegisterM1wfmtFieldPrefixwidthEnumQ RegisterM1wfmtFieldPrefix_widthEnumType = 0x2

	RegisterM1wfmtFieldPrefixwidthShift = 0
	RegisterM1wfmtFieldPrefixwidthMask  = 0x3
)

// GetPrefixwidth The transfer width used for the command prefix, if any
func (r *RegisterM1wfmtType) GetPrefixwidth() RegisterM1wfmtFieldPrefix_widthEnumType {
	return RegisterM1wfmtFieldPrefix_widthEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterM1wfmtFieldPrefixwidthMask) >> RegisterM1wfmtFieldPrefixwidthShift)
}

// SetPrefixwidth The transfer width used for the command prefix, if any
func (r *RegisterM1wfmtType) SetPrefixwidth(value RegisterM1wfmtFieldPrefix_widthEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM1wfmtFieldPrefixwidthMask)|(uint32(value)<<RegisterM1wfmtFieldPrefixwidthShift))
}

type RegisterM1wfmtFieldAddr_widthEnumType uint8

const (
	// RegisterM1wfmtFieldAddrwidthEnumS Single width
	RegisterM1wfmtFieldAddrwidthEnumS RegisterM1wfmtFieldAddr_widthEnumType = 0x0

	// RegisterM1wfmtFieldAddrwidthEnumD Dual width
	RegisterM1wfmtFieldAddrwidthEnumD RegisterM1wfmtFieldAddr_widthEnumType = 0x1

	// RegisterM1wfmtFieldAddrwidthEnumQ Quad width
	RegisterM1wfmtFieldAddrwidthEnumQ RegisterM1wfmtFieldAddr_widthEnumType = 0x2

	RegisterM1wfmtFieldAddrwidthShift = 2
	RegisterM1wfmtFieldAddrwidthMask  = 0xc
)

// GetAddrwidth The transfer width used for the address. The address phase always transfers 24 bits in total.
func (r *RegisterM1wfmtType) GetAddrwidth() RegisterM1wfmtFieldAddr_widthEnumType {
	return RegisterM1wfmtFieldAddr_widthEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterM1wfmtFieldAddrwidthMask) >> RegisterM1wfmtFieldAddrwidthShift)
}

// SetAddrwidth The transfer width used for the address. The address phase always transfers 24 bits in total.
func (r *RegisterM1wfmtType) SetAddrwidth(value RegisterM1wfmtFieldAddr_widthEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM1wfmtFieldAddrwidthMask)|(uint32(value)<<RegisterM1wfmtFieldAddrwidthShift))
}

type RegisterM1wfmtFieldSuffix_widthEnumType uint8

const (
	// RegisterM1wfmtFieldSuffixwidthEnumS Single width
	RegisterM1wfmtFieldSuffixwidthEnumS RegisterM1wfmtFieldSuffix_widthEnumType = 0x0

	// RegisterM1wfmtFieldSuffixwidthEnumD Dual width
	RegisterM1wfmtFieldSuffixwidthEnumD RegisterM1wfmtFieldSuffix_widthEnumType = 0x1

	// RegisterM1wfmtFieldSuffixwidthEnumQ Quad width
	RegisterM1wfmtFieldSuffixwidthEnumQ RegisterM1wfmtFieldSuffix_widthEnumType = 0x2

	RegisterM1wfmtFieldSuffixwidthShift = 4
	RegisterM1wfmtFieldSuffixwidthMask  = 0x30
)

// GetSuffixwidth The width used for the post-address command suffix, if any
func (r *RegisterM1wfmtType) GetSuffixwidth() RegisterM1wfmtFieldSuffix_widthEnumType {
	return RegisterM1wfmtFieldSuffix_widthEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterM1wfmtFieldSuffixwidthMask) >> RegisterM1wfmtFieldSuffixwidthShift)
}

// SetSuffixwidth The width used for the post-address command suffix, if any
func (r *RegisterM1wfmtType) SetSuffixwidth(value RegisterM1wfmtFieldSuffix_widthEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM1wfmtFieldSuffixwidthMask)|(uint32(value)<<RegisterM1wfmtFieldSuffixwidthShift))
}

type RegisterM1wfmtFieldDummy_widthEnumType uint8

const (
	// RegisterM1wfmtFieldDummywidthEnumS Single width
	RegisterM1wfmtFieldDummywidthEnumS RegisterM1wfmtFieldDummy_widthEnumType = 0x0

	// RegisterM1wfmtFieldDummywidthEnumD Dual width
	RegisterM1wfmtFieldDummywidthEnumD RegisterM1wfmtFieldDummy_widthEnumType = 0x1

	// RegisterM1wfmtFieldDummywidthEnumQ Quad width
	RegisterM1wfmtFieldDummywidthEnumQ RegisterM1wfmtFieldDummy_widthEnumType = 0x2

	RegisterM1wfmtFieldDummywidthShift = 6
	RegisterM1wfmtFieldDummywidthMask  = 0xc0
)

// GetDummywidth The width used for the dummy phase, if any. If width is single, SD0/MOSI is held asserted low during the dummy phase, and SD1...SD3 are tristated. If width is dual/quad, all IOs are tristated during the dummy phase.
func (r *RegisterM1wfmtType) GetDummywidth() RegisterM1wfmtFieldDummy_widthEnumType {
	return RegisterM1wfmtFieldDummy_widthEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterM1wfmtFieldDummywidthMask) >> RegisterM1wfmtFieldDummywidthShift)
}

// SetDummywidth The width used for the dummy phase, if any. If width is single, SD0/MOSI is held asserted low during the dummy phase, and SD1...SD3 are tristated. If width is dual/quad, all IOs are tristated during the dummy phase.
func (r *RegisterM1wfmtType) SetDummywidth(value RegisterM1wfmtFieldDummy_widthEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM1wfmtFieldDummywidthMask)|(uint32(value)<<RegisterM1wfmtFieldDummywidthShift))
}

type RegisterM1wfmtFieldData_widthEnumType uint8

const (
	// RegisterM1wfmtFieldDatawidthEnumS Single width
	RegisterM1wfmtFieldDatawidthEnumS RegisterM1wfmtFieldData_widthEnumType = 0x0

	// RegisterM1wfmtFieldDatawidthEnumD Dual width
	RegisterM1wfmtFieldDatawidthEnumD RegisterM1wfmtFieldData_widthEnumType = 0x1

	// RegisterM1wfmtFieldDatawidthEnumQ Quad width
	RegisterM1wfmtFieldDatawidthEnumQ RegisterM1wfmtFieldData_widthEnumType = 0x2

	RegisterM1wfmtFieldDatawidthShift = 8
	RegisterM1wfmtFieldDatawidthMask  = 0x300
)

// GetDatawidth The width used for the data transfer
func (r *RegisterM1wfmtType) GetDatawidth() RegisterM1wfmtFieldData_widthEnumType {
	return RegisterM1wfmtFieldData_widthEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterM1wfmtFieldDatawidthMask) >> RegisterM1wfmtFieldDatawidthShift)
}

// SetDatawidth The width used for the data transfer
func (r *RegisterM1wfmtType) SetDatawidth(value RegisterM1wfmtFieldData_widthEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM1wfmtFieldDatawidthMask)|(uint32(value)<<RegisterM1wfmtFieldDatawidthShift))
}

type RegisterM1wfmtFieldPrefix_lenEnumType bool

const (
	// RegisterM1wfmtFieldPrefixlenEnumNone No prefix
	RegisterM1wfmtFieldPrefixlenEnumNone RegisterM1wfmtFieldPrefix_lenEnumType = false

	// RegisterM1wfmtFieldPrefixlenEnum8 8-bit prefix
	RegisterM1wfmtFieldPrefixlenEnum8 RegisterM1wfmtFieldPrefix_lenEnumType = true

	RegisterM1wfmtFieldPrefixlenShift = 12
	RegisterM1wfmtFieldPrefixlenMask  = 0x1000
)

// GetPrefixlen Length of command prefix, in units of 8 bits. (i.e. 2 cycles for quad width, 4 for dual, 8 for single)
func (r *RegisterM1wfmtType) GetPrefixlen() RegisterM1wfmtFieldPrefix_lenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterM1wfmtFieldPrefixlenMask) != 0
}

// SetPrefixlen Length of command prefix, in units of 8 bits. (i.e. 2 cycles for quad width, 4 for dual, 8 for single)
func (r *RegisterM1wfmtType) SetPrefixlen(value RegisterM1wfmtFieldPrefix_lenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterM1wfmtFieldPrefixlenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterM1wfmtFieldPrefixlenMask)
	}
}

type RegisterM1wfmtFieldSuffix_lenEnumType uint8

const (
	// RegisterM1wfmtFieldSuffixlenEnumNone No suffix
	RegisterM1wfmtFieldSuffixlenEnumNone RegisterM1wfmtFieldSuffix_lenEnumType = 0x0

	// RegisterM1wfmtFieldSuffixlenEnum8 8-bit suffix
	RegisterM1wfmtFieldSuffixlenEnum8 RegisterM1wfmtFieldSuffix_lenEnumType = 0x2

	RegisterM1wfmtFieldSuffixlenShift = 14
	RegisterM1wfmtFieldSuffixlenMask  = 0xc000
)

// GetSuffixlen Length of post-address command suffix, in units of 4 bits. (i.e. 1 cycle for quad width, 2 for dual, 4 for single) Only values of 0 and 8 bits are supported.
func (r *RegisterM1wfmtType) GetSuffixlen() RegisterM1wfmtFieldSuffix_lenEnumType {
	return RegisterM1wfmtFieldSuffix_lenEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterM1wfmtFieldSuffixlenMask) >> RegisterM1wfmtFieldSuffixlenShift)
}

// SetSuffixlen Length of post-address command suffix, in units of 4 bits. (i.e. 1 cycle for quad width, 2 for dual, 4 for single) Only values of 0 and 8 bits are supported.
func (r *RegisterM1wfmtType) SetSuffixlen(value RegisterM1wfmtFieldSuffix_lenEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM1wfmtFieldSuffixlenMask)|(uint32(value)<<RegisterM1wfmtFieldSuffixlenShift))
}

type RegisterM1wfmtFieldDummy_lenEnumType uint8

const (
	// RegisterM1wfmtFieldDummylenEnumNone No dummy phase
	RegisterM1wfmtFieldDummylenEnumNone RegisterM1wfmtFieldDummy_lenEnumType = 0x0

	// RegisterM1wfmtFieldDummylenEnum4 4 dummy bits
	RegisterM1wfmtFieldDummylenEnum4 RegisterM1wfmtFieldDummy_lenEnumType = 0x1

	// RegisterM1wfmtFieldDummylenEnum8 8 dummy bits
	RegisterM1wfmtFieldDummylenEnum8 RegisterM1wfmtFieldDummy_lenEnumType = 0x2

	// RegisterM1wfmtFieldDummylenEnum12 12 dummy bits
	RegisterM1wfmtFieldDummylenEnum12 RegisterM1wfmtFieldDummy_lenEnumType = 0x3

	// RegisterM1wfmtFieldDummylenEnum16 16 dummy bits
	RegisterM1wfmtFieldDummylenEnum16 RegisterM1wfmtFieldDummy_lenEnumType = 0x4

	// RegisterM1wfmtFieldDummylenEnum20 20 dummy bits
	RegisterM1wfmtFieldDummylenEnum20 RegisterM1wfmtFieldDummy_lenEnumType = 0x5

	// RegisterM1wfmtFieldDummylenEnum24 24 dummy bits
	RegisterM1wfmtFieldDummylenEnum24 RegisterM1wfmtFieldDummy_lenEnumType = 0x6

	// RegisterM1wfmtFieldDummylenEnum28 28 dummy bits
	RegisterM1wfmtFieldDummylenEnum28 RegisterM1wfmtFieldDummy_lenEnumType = 0x7

	RegisterM1wfmtFieldDummylenShift = 16
	RegisterM1wfmtFieldDummylenMask  = 0x70000
)

// GetDummylen Length of dummy phase between command suffix and data phase, in units of 4 bits. (i.e. 1 cycle for quad width, 2 for dual, 4 for single)
func (r *RegisterM1wfmtType) GetDummylen() RegisterM1wfmtFieldDummy_lenEnumType {
	return RegisterM1wfmtFieldDummy_lenEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterM1wfmtFieldDummylenMask) >> RegisterM1wfmtFieldDummylenShift)
}

// SetDummylen Length of dummy phase between command suffix and data phase, in units of 4 bits. (i.e. 1 cycle for quad width, 2 for dual, 4 for single)
func (r *RegisterM1wfmtType) SetDummylen(value RegisterM1wfmtFieldDummy_lenEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM1wfmtFieldDummylenMask)|(uint32(value)<<RegisterM1wfmtFieldDummylenShift))
}

const (
	RegisterM1wfmtFieldDtrShift = 28
	RegisterM1wfmtFieldDtrMask  = 0x10000000
)

// GetDtr Enable double transfer rate (DTR) for write commands: address, suffix and write data phases are active on both edges of SCK. SDO data is launched centre-aligned on each SCK edge, and SDI data is captured on the SCK edge that follows its launch. DTR is implemented by halving the clock rate; SCK has a period of 2 x CLK_DIV throughout the transfer. The prefix and dummy phases are still single transfer rate. If the suffix is quad-width, it must be 0 or 8 bits in length, to ensure an even number of SCK edges.
func (r *RegisterM1wfmtType) GetDtr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterM1wfmtFieldDtrMask) != 0
}

// SetDtr Enable double transfer rate (DTR) for write commands: address, suffix and write data phases are active on both edges of SCK. SDO data is launched centre-aligned on each SCK edge, and SDI data is captured on the SCK edge that follows its launch. DTR is implemented by halving the clock rate; SCK has a period of 2 x CLK_DIV throughout the transfer. The prefix and dummy phases are still single transfer rate. If the suffix is quad-width, it must be 0 or 8 bits in length, to ensure an even number of SCK edges.
func (r *RegisterM1wfmtType) SetDtr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterM1wfmtFieldDtrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterM1wfmtFieldDtrMask)
	}
}

// RegisterM1wcmdType Command constants used for writes to memory address window 1. The reset value of the M1_WCMD register is configured to support a basic 02h serial write transfer with no additional configuration.
type RegisterM1wcmdType uint32

func (r *RegisterM1wcmdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterM1wcmdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterM1wcmdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterM1wcmdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterM1wcmdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterM1wcmdFieldPrefixShift = 0
	RegisterM1wcmdFieldPrefixMask  = 0xff
)

// GetPrefix The command prefix bits to prepend on each new transfer, if Mx_WFMT_PREFIX_LEN is nonzero.
func (r *RegisterM1wcmdType) GetPrefix() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterM1wcmdFieldPrefixMask) >> RegisterM1wcmdFieldPrefixShift)
}

// SetPrefix The command prefix bits to prepend on each new transfer, if Mx_WFMT_PREFIX_LEN is nonzero.
func (r *RegisterM1wcmdType) SetPrefix(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM1wcmdFieldPrefixMask)|(uint32(value)<<RegisterM1wcmdFieldPrefixShift))
}

const (
	RegisterM1wcmdFieldSuffixShift = 8
	RegisterM1wcmdFieldSuffixMask  = 0xff00
)

// GetSuffix The command suffix bits following the address, if Mx_WFMT_SUFFIX_LEN is nonzero.
func (r *RegisterM1wcmdType) GetSuffix() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterM1wcmdFieldSuffixMask) >> RegisterM1wcmdFieldSuffixShift)
}

// SetSuffix The command suffix bits following the address, if Mx_WFMT_SUFFIX_LEN is nonzero.
func (r *RegisterM1wcmdType) SetSuffix(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterM1wcmdFieldSuffixMask)|(uint32(value)<<RegisterM1wcmdFieldSuffixShift))
}

// RegisterAtrans0Type Configure address translation for XIP virtual addresses 0x000000 through 0x3fffff (a 4 MiB window starting at +0 MiB). Address translation allows a program image to be executed in place at multiple physical flash addresses (for example, a double-buffered flash image for over-the-air updates), without the overhead of position-independent code. At reset, the address translation registers are initialised to an identity mapping, so that they can be ignored if address translation is not required. Note that the XIP cache is fully virtually addressed, so a cache flush is required after changing the address translation.
type RegisterAtrans0Type uint32

func (r *RegisterAtrans0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAtrans0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAtrans0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAtrans0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAtrans0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAtrans0FieldBaseShift = 0
	RegisterAtrans0FieldBaseMask  = 0xfff
)

// GetBase Physical address base for this virtual address range, in units of 4 kiB (one flash sector). Taking a 24-bit virtual address, firstly bits 23:22 (the two MSBs) are masked to zero, and then BASE is added to bits 23:12 (the upper 12 bits) to form the physical address. Translation wraps on a 16 MiB boundary.
func (r *RegisterAtrans0Type) GetBase() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAtrans0FieldBaseMask) >> RegisterAtrans0FieldBaseShift)
}

// SetBase Physical address base for this virtual address range, in units of 4 kiB (one flash sector). Taking a 24-bit virtual address, firstly bits 23:22 (the two MSBs) are masked to zero, and then BASE is added to bits 23:12 (the upper 12 bits) to form the physical address. Translation wraps on a 16 MiB boundary.
func (r *RegisterAtrans0Type) SetBase(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAtrans0FieldBaseMask)|(uint32(value)<<RegisterAtrans0FieldBaseShift))
}

const (
	RegisterAtrans0FieldSizeShift = 16
	RegisterAtrans0FieldSizeMask  = 0x7ff0000
)

// GetSize Translation aperture size for this virtual address range, in units of 4 kiB (one flash sector). Bits 21:12 of the virtual address are compared to SIZE. Offsets greater than SIZE return a bus error, and do not cause a QSPI access.
func (r *RegisterAtrans0Type) GetSize() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAtrans0FieldSizeMask) >> RegisterAtrans0FieldSizeShift)
}

// SetSize Translation aperture size for this virtual address range, in units of 4 kiB (one flash sector). Bits 21:12 of the virtual address are compared to SIZE. Offsets greater than SIZE return a bus error, and do not cause a QSPI access.
func (r *RegisterAtrans0Type) SetSize(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAtrans0FieldSizeMask)|(uint32(value)<<RegisterAtrans0FieldSizeShift))
}

// RegisterAtrans1Type Configure address translation for XIP virtual addresses 0x400000 through 0x7fffff (a 4 MiB window starting at +4 MiB). Address translation allows a program image to be executed in place at multiple physical flash addresses (for example, a double-buffered flash image for over-the-air updates), without the overhead of position-independent code. At reset, the address translation registers are initialised to an identity mapping, so that they can be ignored if address translation is not required. Note that the XIP cache is fully virtually addressed, so a cache flush is required after changing the address translation.
type RegisterAtrans1Type uint32

func (r *RegisterAtrans1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAtrans1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAtrans1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAtrans1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAtrans1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAtrans1FieldBaseShift = 0
	RegisterAtrans1FieldBaseMask  = 0xfff
)

// GetBase Physical address base for this virtual address range, in units of 4 kiB (one flash sector). Taking a 24-bit virtual address, firstly bits 23:22 (the two MSBs) are masked to zero, and then BASE is added to bits 23:12 (the upper 12 bits) to form the physical address. Translation wraps on a 16 MiB boundary.
func (r *RegisterAtrans1Type) GetBase() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAtrans1FieldBaseMask) >> RegisterAtrans1FieldBaseShift)
}

// SetBase Physical address base for this virtual address range, in units of 4 kiB (one flash sector). Taking a 24-bit virtual address, firstly bits 23:22 (the two MSBs) are masked to zero, and then BASE is added to bits 23:12 (the upper 12 bits) to form the physical address. Translation wraps on a 16 MiB boundary.
func (r *RegisterAtrans1Type) SetBase(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAtrans1FieldBaseMask)|(uint32(value)<<RegisterAtrans1FieldBaseShift))
}

const (
	RegisterAtrans1FieldSizeShift = 16
	RegisterAtrans1FieldSizeMask  = 0x7ff0000
)

// GetSize Translation aperture size for this virtual address range, in units of 4 kiB (one flash sector). Bits 21:12 of the virtual address are compared to SIZE. Offsets greater than SIZE return a bus error, and do not cause a QSPI access.
func (r *RegisterAtrans1Type) GetSize() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAtrans1FieldSizeMask) >> RegisterAtrans1FieldSizeShift)
}

// SetSize Translation aperture size for this virtual address range, in units of 4 kiB (one flash sector). Bits 21:12 of the virtual address are compared to SIZE. Offsets greater than SIZE return a bus error, and do not cause a QSPI access.
func (r *RegisterAtrans1Type) SetSize(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAtrans1FieldSizeMask)|(uint32(value)<<RegisterAtrans1FieldSizeShift))
}

// RegisterAtrans2Type Configure address translation for XIP virtual addresses 0x800000 through 0xbfffff (a 4 MiB window starting at +8 MiB). Address translation allows a program image to be executed in place at multiple physical flash addresses (for example, a double-buffered flash image for over-the-air updates), without the overhead of position-independent code. At reset, the address translation registers are initialised to an identity mapping, so that they can be ignored if address translation is not required. Note that the XIP cache is fully virtually addressed, so a cache flush is required after changing the address translation.
type RegisterAtrans2Type uint32

func (r *RegisterAtrans2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAtrans2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAtrans2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAtrans2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAtrans2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAtrans2FieldBaseShift = 0
	RegisterAtrans2FieldBaseMask  = 0xfff
)

// GetBase Physical address base for this virtual address range, in units of 4 kiB (one flash sector). Taking a 24-bit virtual address, firstly bits 23:22 (the two MSBs) are masked to zero, and then BASE is added to bits 23:12 (the upper 12 bits) to form the physical address. Translation wraps on a 16 MiB boundary.
func (r *RegisterAtrans2Type) GetBase() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAtrans2FieldBaseMask) >> RegisterAtrans2FieldBaseShift)
}

// SetBase Physical address base for this virtual address range, in units of 4 kiB (one flash sector). Taking a 24-bit virtual address, firstly bits 23:22 (the two MSBs) are masked to zero, and then BASE is added to bits 23:12 (the upper 12 bits) to form the physical address. Translation wraps on a 16 MiB boundary.
func (r *RegisterAtrans2Type) SetBase(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAtrans2FieldBaseMask)|(uint32(value)<<RegisterAtrans2FieldBaseShift))
}

const (
	RegisterAtrans2FieldSizeShift = 16
	RegisterAtrans2FieldSizeMask  = 0x7ff0000
)

// GetSize Translation aperture size for this virtual address range, in units of 4 kiB (one flash sector). Bits 21:12 of the virtual address are compared to SIZE. Offsets greater than SIZE return a bus error, and do not cause a QSPI access.
func (r *RegisterAtrans2Type) GetSize() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAtrans2FieldSizeMask) >> RegisterAtrans2FieldSizeShift)
}

// SetSize Translation aperture size for this virtual address range, in units of 4 kiB (one flash sector). Bits 21:12 of the virtual address are compared to SIZE. Offsets greater than SIZE return a bus error, and do not cause a QSPI access.
func (r *RegisterAtrans2Type) SetSize(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAtrans2FieldSizeMask)|(uint32(value)<<RegisterAtrans2FieldSizeShift))
}

// RegisterAtrans3Type Configure address translation for XIP virtual addresses 0xc00000 through 0xffffff (a 4 MiB window starting at +12 MiB). Address translation allows a program image to be executed in place at multiple physical flash addresses (for example, a double-buffered flash image for over-the-air updates), without the overhead of position-independent code. At reset, the address translation registers are initialised to an identity mapping, so that they can be ignored if address translation is not required. Note that the XIP cache is fully virtually addressed, so a cache flush is required after changing the address translation.
type RegisterAtrans3Type uint32

func (r *RegisterAtrans3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAtrans3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAtrans3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAtrans3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAtrans3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAtrans3FieldBaseShift = 0
	RegisterAtrans3FieldBaseMask  = 0xfff
)

// GetBase Physical address base for this virtual address range, in units of 4 kiB (one flash sector). Taking a 24-bit virtual address, firstly bits 23:22 (the two MSBs) are masked to zero, and then BASE is added to bits 23:12 (the upper 12 bits) to form the physical address. Translation wraps on a 16 MiB boundary.
func (r *RegisterAtrans3Type) GetBase() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAtrans3FieldBaseMask) >> RegisterAtrans3FieldBaseShift)
}

// SetBase Physical address base for this virtual address range, in units of 4 kiB (one flash sector). Taking a 24-bit virtual address, firstly bits 23:22 (the two MSBs) are masked to zero, and then BASE is added to bits 23:12 (the upper 12 bits) to form the physical address. Translation wraps on a 16 MiB boundary.
func (r *RegisterAtrans3Type) SetBase(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAtrans3FieldBaseMask)|(uint32(value)<<RegisterAtrans3FieldBaseShift))
}

const (
	RegisterAtrans3FieldSizeShift = 16
	RegisterAtrans3FieldSizeMask  = 0x7ff0000
)

// GetSize Translation aperture size for this virtual address range, in units of 4 kiB (one flash sector). Bits 21:12 of the virtual address are compared to SIZE. Offsets greater than SIZE return a bus error, and do not cause a QSPI access.
func (r *RegisterAtrans3Type) GetSize() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAtrans3FieldSizeMask) >> RegisterAtrans3FieldSizeShift)
}

// SetSize Translation aperture size for this virtual address range, in units of 4 kiB (one flash sector). Bits 21:12 of the virtual address are compared to SIZE. Offsets greater than SIZE return a bus error, and do not cause a QSPI access.
func (r *RegisterAtrans3Type) SetSize(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAtrans3FieldSizeMask)|(uint32(value)<<RegisterAtrans3FieldSizeShift))
}

// RegisterAtrans4Type Configure address translation for XIP virtual addresses 0x1000000 through 0x13fffff (a 4 MiB window starting at +16 MiB). Address translation allows a program image to be executed in place at multiple physical flash addresses (for example, a double-buffered flash image for over-the-air updates), without the overhead of position-independent code. At reset, the address translation registers are initialised to an identity mapping, so that they can be ignored if address translation is not required. Note that the XIP cache is fully virtually addressed, so a cache flush is required after changing the address translation.
type RegisterAtrans4Type uint32

func (r *RegisterAtrans4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAtrans4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAtrans4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAtrans4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAtrans4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAtrans4FieldBaseShift = 0
	RegisterAtrans4FieldBaseMask  = 0xfff
)

// GetBase Physical address base for this virtual address range, in units of 4 kiB (one flash sector). Taking a 24-bit virtual address, firstly bits 23:22 (the two MSBs) are masked to zero, and then BASE is added to bits 23:12 (the upper 12 bits) to form the physical address. Translation wraps on a 16 MiB boundary.
func (r *RegisterAtrans4Type) GetBase() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAtrans4FieldBaseMask) >> RegisterAtrans4FieldBaseShift)
}

// SetBase Physical address base for this virtual address range, in units of 4 kiB (one flash sector). Taking a 24-bit virtual address, firstly bits 23:22 (the two MSBs) are masked to zero, and then BASE is added to bits 23:12 (the upper 12 bits) to form the physical address. Translation wraps on a 16 MiB boundary.
func (r *RegisterAtrans4Type) SetBase(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAtrans4FieldBaseMask)|(uint32(value)<<RegisterAtrans4FieldBaseShift))
}

const (
	RegisterAtrans4FieldSizeShift = 16
	RegisterAtrans4FieldSizeMask  = 0x7ff0000
)

// GetSize Translation aperture size for this virtual address range, in units of 4 kiB (one flash sector). Bits 21:12 of the virtual address are compared to SIZE. Offsets greater than SIZE return a bus error, and do not cause a QSPI access.
func (r *RegisterAtrans4Type) GetSize() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAtrans4FieldSizeMask) >> RegisterAtrans4FieldSizeShift)
}

// SetSize Translation aperture size for this virtual address range, in units of 4 kiB (one flash sector). Bits 21:12 of the virtual address are compared to SIZE. Offsets greater than SIZE return a bus error, and do not cause a QSPI access.
func (r *RegisterAtrans4Type) SetSize(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAtrans4FieldSizeMask)|(uint32(value)<<RegisterAtrans4FieldSizeShift))
}

// RegisterAtrans5Type Configure address translation for XIP virtual addresses 0x1400000 through 0x17fffff (a 4 MiB window starting at +20 MiB). Address translation allows a program image to be executed in place at multiple physical flash addresses (for example, a double-buffered flash image for over-the-air updates), without the overhead of position-independent code. At reset, the address translation registers are initialised to an identity mapping, so that they can be ignored if address translation is not required. Note that the XIP cache is fully virtually addressed, so a cache flush is required after changing the address translation.
type RegisterAtrans5Type uint32

func (r *RegisterAtrans5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAtrans5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAtrans5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAtrans5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAtrans5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAtrans5FieldBaseShift = 0
	RegisterAtrans5FieldBaseMask  = 0xfff
)

// GetBase Physical address base for this virtual address range, in units of 4 kiB (one flash sector). Taking a 24-bit virtual address, firstly bits 23:22 (the two MSBs) are masked to zero, and then BASE is added to bits 23:12 (the upper 12 bits) to form the physical address. Translation wraps on a 16 MiB boundary.
func (r *RegisterAtrans5Type) GetBase() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAtrans5FieldBaseMask) >> RegisterAtrans5FieldBaseShift)
}

// SetBase Physical address base for this virtual address range, in units of 4 kiB (one flash sector). Taking a 24-bit virtual address, firstly bits 23:22 (the two MSBs) are masked to zero, and then BASE is added to bits 23:12 (the upper 12 bits) to form the physical address. Translation wraps on a 16 MiB boundary.
func (r *RegisterAtrans5Type) SetBase(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAtrans5FieldBaseMask)|(uint32(value)<<RegisterAtrans5FieldBaseShift))
}

const (
	RegisterAtrans5FieldSizeShift = 16
	RegisterAtrans5FieldSizeMask  = 0x7ff0000
)

// GetSize Translation aperture size for this virtual address range, in units of 4 kiB (one flash sector). Bits 21:12 of the virtual address are compared to SIZE. Offsets greater than SIZE return a bus error, and do not cause a QSPI access.
func (r *RegisterAtrans5Type) GetSize() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAtrans5FieldSizeMask) >> RegisterAtrans5FieldSizeShift)
}

// SetSize Translation aperture size for this virtual address range, in units of 4 kiB (one flash sector). Bits 21:12 of the virtual address are compared to SIZE. Offsets greater than SIZE return a bus error, and do not cause a QSPI access.
func (r *RegisterAtrans5Type) SetSize(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAtrans5FieldSizeMask)|(uint32(value)<<RegisterAtrans5FieldSizeShift))
}

// RegisterAtrans6Type Configure address translation for XIP virtual addresses 0x1800000 through 0x1bfffff (a 4 MiB window starting at +24 MiB). Address translation allows a program image to be executed in place at multiple physical flash addresses (for example, a double-buffered flash image for over-the-air updates), without the overhead of position-independent code. At reset, the address translation registers are initialised to an identity mapping, so that they can be ignored if address translation is not required. Note that the XIP cache is fully virtually addressed, so a cache flush is required after changing the address translation.
type RegisterAtrans6Type uint32

func (r *RegisterAtrans6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAtrans6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAtrans6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAtrans6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAtrans6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAtrans6FieldBaseShift = 0
	RegisterAtrans6FieldBaseMask  = 0xfff
)

// GetBase Physical address base for this virtual address range, in units of 4 kiB (one flash sector). Taking a 24-bit virtual address, firstly bits 23:22 (the two MSBs) are masked to zero, and then BASE is added to bits 23:12 (the upper 12 bits) to form the physical address. Translation wraps on a 16 MiB boundary.
func (r *RegisterAtrans6Type) GetBase() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAtrans6FieldBaseMask) >> RegisterAtrans6FieldBaseShift)
}

// SetBase Physical address base for this virtual address range, in units of 4 kiB (one flash sector). Taking a 24-bit virtual address, firstly bits 23:22 (the two MSBs) are masked to zero, and then BASE is added to bits 23:12 (the upper 12 bits) to form the physical address. Translation wraps on a 16 MiB boundary.
func (r *RegisterAtrans6Type) SetBase(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAtrans6FieldBaseMask)|(uint32(value)<<RegisterAtrans6FieldBaseShift))
}

const (
	RegisterAtrans6FieldSizeShift = 16
	RegisterAtrans6FieldSizeMask  = 0x7ff0000
)

// GetSize Translation aperture size for this virtual address range, in units of 4 kiB (one flash sector). Bits 21:12 of the virtual address are compared to SIZE. Offsets greater than SIZE return a bus error, and do not cause a QSPI access.
func (r *RegisterAtrans6Type) GetSize() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAtrans6FieldSizeMask) >> RegisterAtrans6FieldSizeShift)
}

// SetSize Translation aperture size for this virtual address range, in units of 4 kiB (one flash sector). Bits 21:12 of the virtual address are compared to SIZE. Offsets greater than SIZE return a bus error, and do not cause a QSPI access.
func (r *RegisterAtrans6Type) SetSize(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAtrans6FieldSizeMask)|(uint32(value)<<RegisterAtrans6FieldSizeShift))
}

// RegisterAtrans7Type Configure address translation for XIP virtual addresses 0x1c00000 through 0x1ffffff (a 4 MiB window starting at +28 MiB). Address translation allows a program image to be executed in place at multiple physical flash addresses (for example, a double-buffered flash image for over-the-air updates), without the overhead of position-independent code. At reset, the address translation registers are initialised to an identity mapping, so that they can be ignored if address translation is not required. Note that the XIP cache is fully virtually addressed, so a cache flush is required after changing the address translation.
type RegisterAtrans7Type uint32

func (r *RegisterAtrans7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAtrans7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAtrans7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAtrans7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAtrans7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAtrans7FieldBaseShift = 0
	RegisterAtrans7FieldBaseMask  = 0xfff
)

// GetBase Physical address base for this virtual address range, in units of 4 kiB (one flash sector). Taking a 24-bit virtual address, firstly bits 23:22 (the two MSBs) are masked to zero, and then BASE is added to bits 23:12 (the upper 12 bits) to form the physical address. Translation wraps on a 16 MiB boundary.
func (r *RegisterAtrans7Type) GetBase() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAtrans7FieldBaseMask) >> RegisterAtrans7FieldBaseShift)
}

// SetBase Physical address base for this virtual address range, in units of 4 kiB (one flash sector). Taking a 24-bit virtual address, firstly bits 23:22 (the two MSBs) are masked to zero, and then BASE is added to bits 23:12 (the upper 12 bits) to form the physical address. Translation wraps on a 16 MiB boundary.
func (r *RegisterAtrans7Type) SetBase(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAtrans7FieldBaseMask)|(uint32(value)<<RegisterAtrans7FieldBaseShift))
}

const (
	RegisterAtrans7FieldSizeShift = 16
	RegisterAtrans7FieldSizeMask  = 0x7ff0000
)

// GetSize Translation aperture size for this virtual address range, in units of 4 kiB (one flash sector). Bits 21:12 of the virtual address are compared to SIZE. Offsets greater than SIZE return a bus error, and do not cause a QSPI access.
func (r *RegisterAtrans7Type) GetSize() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAtrans7FieldSizeMask) >> RegisterAtrans7FieldSizeShift)
}

// SetSize Translation aperture size for this virtual address range, in units of 4 kiB (one flash sector). Bits 21:12 of the virtual address are compared to SIZE. Offsets greater than SIZE return a bus error, and do not cause a QSPI access.
func (r *RegisterAtrans7Type) SetSize(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAtrans7FieldSizeMask)|(uint32(value)<<RegisterAtrans7FieldSizeShift))
}
