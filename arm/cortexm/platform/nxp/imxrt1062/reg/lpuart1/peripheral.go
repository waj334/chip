//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package lpuart1

import (
	"unsafe"
	"volatile"
)

var (
	Lpuart1 = (*_lpuart1)(unsafe.Pointer(uintptr(0x40184000)))
	Lpuart2 = (*_lpuart1)(unsafe.Pointer(uintptr(0x40188000)))
	Lpuart3 = (*_lpuart1)(unsafe.Pointer(uintptr(0x4018c000)))
	Lpuart4 = (*_lpuart1)(unsafe.Pointer(uintptr(0x40190000)))
	Lpuart5 = (*_lpuart1)(unsafe.Pointer(uintptr(0x40194000)))
	Lpuart6 = (*_lpuart1)(unsafe.Pointer(uintptr(0x40198000)))
	Lpuart7 = (*_lpuart1)(unsafe.Pointer(uintptr(0x4019c000)))
	Lpuart8 = (*_lpuart1)(unsafe.Pointer(uintptr(0x401a0000)))

	Instances = [8]*_lpuart1{
		Lpuart1,
		Lpuart2,
		Lpuart3,
		Lpuart4,
		Lpuart5,
		Lpuart6,
		Lpuart7,
		Lpuart8,
	}
)

type _lpuart1 struct {
	Verid  RegisterVeridType
	Param  RegisterParamType
	Global RegisterGlobalType
	Pincfg RegisterPincfgType
	Baud   RegisterBaudType
	Stat   RegisterStatType
	Ctrl   RegisterCtrlType
	Data   RegisterDataType
	Match  RegisterMatchType
	Modir  RegisterModirType
	Fifo   RegisterFifoType
	Water  RegisterWaterType
}

// RegisterVeridType Version ID Register
type RegisterVeridType uint32

func (r *RegisterVeridType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterVeridType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterVeridType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterVeridType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterVeridType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterVeridFieldFeatureEnumType uint16

const (
	// RegisterVeridFieldFeatureEnumFeature_1 Standard feature set.
	RegisterVeridFieldFeatureEnumFeature_1 RegisterVeridFieldFeatureEnumType = 0x1

	// RegisterVeridFieldFeatureEnumFeature_3 Standard feature set with MODEM/IrDA support.
	RegisterVeridFieldFeatureEnumFeature_3 RegisterVeridFieldFeatureEnumType = 0x3

	RegisterVeridFieldFeatureShift = 0
	RegisterVeridFieldFeatureMask  = 0xffff
)

// GetFeature Feature Identification Number
func (r *RegisterVeridType) GetFeature() RegisterVeridFieldFeatureEnumType {
	return RegisterVeridFieldFeatureEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterVeridFieldFeatureMask) >> RegisterVeridFieldFeatureShift)
}

const (
	RegisterVeridFieldMinorShift = 16
	RegisterVeridFieldMinorMask  = 0xff0000
)

// GetMinor Minor Version Number
func (r *RegisterVeridType) GetMinor() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterVeridFieldMinorMask) >> RegisterVeridFieldMinorShift)
}

const (
	RegisterVeridFieldMajorShift = 24
	RegisterVeridFieldMajorMask  = 0xff000000
)

// GetMajor Major Version Number
func (r *RegisterVeridType) GetMajor() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterVeridFieldMajorMask) >> RegisterVeridFieldMajorShift)
}

// RegisterParamType Parameter Register
type RegisterParamType uint32

func (r *RegisterParamType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterParamType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterParamType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterParamType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterParamType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterParamFieldTxfifoShift = 0
	RegisterParamFieldTxfifoMask  = 0xff
)

// GetTxfifo Transmit FIFO Size
func (r *RegisterParamType) GetTxfifo() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterParamFieldTxfifoMask) >> RegisterParamFieldTxfifoShift)
}

const (
	RegisterParamFieldRxfifoShift = 8
	RegisterParamFieldRxfifoMask  = 0xff00
)

// GetRxfifo Receive FIFO Size
func (r *RegisterParamType) GetRxfifo() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterParamFieldRxfifoMask) >> RegisterParamFieldRxfifoShift)
}

// RegisterGlobalType LPUART Global Register
type RegisterGlobalType uint32

func (r *RegisterGlobalType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGlobalType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGlobalType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGlobalType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGlobalType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterGlobalFieldRstEnumType bool

const (
	// RegisterGlobalFieldRstEnumRst_0 Module is not reset.
	RegisterGlobalFieldRstEnumRst_0 RegisterGlobalFieldRstEnumType = false

	// RegisterGlobalFieldRstEnumRst_1 Module is reset.
	RegisterGlobalFieldRstEnumRst_1 RegisterGlobalFieldRstEnumType = true

	RegisterGlobalFieldRstShift = 1
	RegisterGlobalFieldRstMask  = 0x2
)

// GetRst Software Reset
func (r *RegisterGlobalType) GetRst() RegisterGlobalFieldRstEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGlobalFieldRstMask) != 0
}

// SetRst Software Reset
func (r *RegisterGlobalType) SetRst(value RegisterGlobalFieldRstEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGlobalFieldRstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGlobalFieldRstMask)
	}
}

// RegisterPincfgType LPUART Pin Configuration Register
type RegisterPincfgType uint32

func (r *RegisterPincfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPincfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPincfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPincfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPincfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPincfgFieldTrgselEnumType uint8

const (
	// RegisterPincfgFieldTrgselEnumTrgsel_0 Input trigger is disabled.
	RegisterPincfgFieldTrgselEnumTrgsel_0 RegisterPincfgFieldTrgselEnumType = 0x0

	// RegisterPincfgFieldTrgselEnumTrgsel_1 Input trigger is used instead of RXD pin input.
	RegisterPincfgFieldTrgselEnumTrgsel_1 RegisterPincfgFieldTrgselEnumType = 0x1

	// RegisterPincfgFieldTrgselEnumTrgsel_2 Input trigger is used instead of CTS_B pin input.
	RegisterPincfgFieldTrgselEnumTrgsel_2 RegisterPincfgFieldTrgselEnumType = 0x2

	// RegisterPincfgFieldTrgselEnumTrgsel_3 Input trigger is used to modulate the TXD pin output. The TXD pin output (after TXINV configuration) is ANDed with the input trigger.
	RegisterPincfgFieldTrgselEnumTrgsel_3 RegisterPincfgFieldTrgselEnumType = 0x3

	RegisterPincfgFieldTrgselShift = 0
	RegisterPincfgFieldTrgselMask  = 0x3
)

// GetTrgsel Trigger Select
func (r *RegisterPincfgType) GetTrgsel() RegisterPincfgFieldTrgselEnumType {
	return RegisterPincfgFieldTrgselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPincfgFieldTrgselMask) >> RegisterPincfgFieldTrgselShift)
}

// SetTrgsel Trigger Select
func (r *RegisterPincfgType) SetTrgsel(value RegisterPincfgFieldTrgselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPincfgFieldTrgselMask)|(uint32(value)<<RegisterPincfgFieldTrgselShift))
}

// RegisterBaudType LPUART Baud Rate Register
type RegisterBaudType uint32

func (r *RegisterBaudType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBaudType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBaudType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBaudType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBaudType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBaudFieldSbrShift = 0
	RegisterBaudFieldSbrMask  = 0x1fff
)

// GetSbr Baud Rate Modulo Divisor.
func (r *RegisterBaudType) GetSbr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBaudFieldSbrMask) >> RegisterBaudFieldSbrShift)
}

// SetSbr Baud Rate Modulo Divisor.
func (r *RegisterBaudType) SetSbr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBaudFieldSbrMask)|(uint32(value)<<RegisterBaudFieldSbrShift))
}

type RegisterBaudFieldSbnsEnumType bool

const (
	// RegisterBaudFieldSbnsEnumSbns_0 One stop bit.
	RegisterBaudFieldSbnsEnumSbns_0 RegisterBaudFieldSbnsEnumType = false

	// RegisterBaudFieldSbnsEnumSbns_1 Two stop bits.
	RegisterBaudFieldSbnsEnumSbns_1 RegisterBaudFieldSbnsEnumType = true

	RegisterBaudFieldSbnsShift = 13
	RegisterBaudFieldSbnsMask  = 0x2000
)

// GetSbns Stop Bit Number Select
func (r *RegisterBaudType) GetSbns() RegisterBaudFieldSbnsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBaudFieldSbnsMask) != 0
}

// SetSbns Stop Bit Number Select
func (r *RegisterBaudType) SetSbns(value RegisterBaudFieldSbnsEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBaudFieldSbnsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBaudFieldSbnsMask)
	}
}

type RegisterBaudFieldRxedgieEnumType bool

const (
	// RegisterBaudFieldRxedgieEnumRxedgie_0 Hardware interrupts from STAT[RXEDGIF] are disabled.
	RegisterBaudFieldRxedgieEnumRxedgie_0 RegisterBaudFieldRxedgieEnumType = false

	// RegisterBaudFieldRxedgieEnumRxedgie_1 Hardware interrupt is requested when STAT[RXEDGIF] flag is 1.
	RegisterBaudFieldRxedgieEnumRxedgie_1 RegisterBaudFieldRxedgieEnumType = true

	RegisterBaudFieldRxedgieShift = 14
	RegisterBaudFieldRxedgieMask  = 0x4000
)

// GetRxedgie RX Input Active Edge Interrupt Enable
func (r *RegisterBaudType) GetRxedgie() RegisterBaudFieldRxedgieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBaudFieldRxedgieMask) != 0
}

// SetRxedgie RX Input Active Edge Interrupt Enable
func (r *RegisterBaudType) SetRxedgie(value RegisterBaudFieldRxedgieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBaudFieldRxedgieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBaudFieldRxedgieMask)
	}
}

type RegisterBaudFieldLbkdieEnumType bool

const (
	// RegisterBaudFieldLbkdieEnumLbkdie_0 Hardware interrupts from STAT[LBKDIF] flag are disabled (use polling).
	RegisterBaudFieldLbkdieEnumLbkdie_0 RegisterBaudFieldLbkdieEnumType = false

	// RegisterBaudFieldLbkdieEnumLbkdie_1 Hardware interrupt requested when STAT[LBKDIF] flag is 1.
	RegisterBaudFieldLbkdieEnumLbkdie_1 RegisterBaudFieldLbkdieEnumType = true

	RegisterBaudFieldLbkdieShift = 15
	RegisterBaudFieldLbkdieMask  = 0x8000
)

// GetLbkdie LIN Break Detect Interrupt Enable
func (r *RegisterBaudType) GetLbkdie() RegisterBaudFieldLbkdieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBaudFieldLbkdieMask) != 0
}

// SetLbkdie LIN Break Detect Interrupt Enable
func (r *RegisterBaudType) SetLbkdie(value RegisterBaudFieldLbkdieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBaudFieldLbkdieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBaudFieldLbkdieMask)
	}
}

type RegisterBaudFieldResyncdisEnumType bool

const (
	// RegisterBaudFieldResyncdisEnumResyncdis_0 Resynchronization during received data word is supported
	RegisterBaudFieldResyncdisEnumResyncdis_0 RegisterBaudFieldResyncdisEnumType = false

	// RegisterBaudFieldResyncdisEnumResyncdis_1 Resynchronization during received data word is disabled
	RegisterBaudFieldResyncdisEnumResyncdis_1 RegisterBaudFieldResyncdisEnumType = true

	RegisterBaudFieldResyncdisShift = 16
	RegisterBaudFieldResyncdisMask  = 0x10000
)

// GetResyncdis Resynchronization Disable
func (r *RegisterBaudType) GetResyncdis() RegisterBaudFieldResyncdisEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBaudFieldResyncdisMask) != 0
}

// SetResyncdis Resynchronization Disable
func (r *RegisterBaudType) SetResyncdis(value RegisterBaudFieldResyncdisEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBaudFieldResyncdisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBaudFieldResyncdisMask)
	}
}

type RegisterBaudFieldBothedgeEnumType bool

const (
	// RegisterBaudFieldBothedgeEnumBothedge_0 Receiver samples input data using the rising edge of the baud rate clock.
	RegisterBaudFieldBothedgeEnumBothedge_0 RegisterBaudFieldBothedgeEnumType = false

	// RegisterBaudFieldBothedgeEnumBothedge_1 Receiver samples input data using the rising and falling edge of the baud rate clock.
	RegisterBaudFieldBothedgeEnumBothedge_1 RegisterBaudFieldBothedgeEnumType = true

	RegisterBaudFieldBothedgeShift = 17
	RegisterBaudFieldBothedgeMask  = 0x20000
)

// GetBothedge Both Edge Sampling
func (r *RegisterBaudType) GetBothedge() RegisterBaudFieldBothedgeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBaudFieldBothedgeMask) != 0
}

// SetBothedge Both Edge Sampling
func (r *RegisterBaudType) SetBothedge(value RegisterBaudFieldBothedgeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBaudFieldBothedgeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBaudFieldBothedgeMask)
	}
}

type RegisterBaudFieldMatcfgEnumType uint8

const (
	// RegisterBaudFieldMatcfgEnumMatcfg_0 Address Match Wakeup
	RegisterBaudFieldMatcfgEnumMatcfg_0 RegisterBaudFieldMatcfgEnumType = 0x0

	// RegisterBaudFieldMatcfgEnumMatcfg_1 Idle Match Wakeup
	RegisterBaudFieldMatcfgEnumMatcfg_1 RegisterBaudFieldMatcfgEnumType = 0x1

	// RegisterBaudFieldMatcfgEnumMatcfg_2 Match On and Match Off
	RegisterBaudFieldMatcfgEnumMatcfg_2 RegisterBaudFieldMatcfgEnumType = 0x2

	// RegisterBaudFieldMatcfgEnumMatcfg_3 Enables RWU on Data Match and Match On/Off for transmitter CTS input
	RegisterBaudFieldMatcfgEnumMatcfg_3 RegisterBaudFieldMatcfgEnumType = 0x3

	RegisterBaudFieldMatcfgShift = 18
	RegisterBaudFieldMatcfgMask  = 0xc0000
)

// GetMatcfg Match Configuration
func (r *RegisterBaudType) GetMatcfg() RegisterBaudFieldMatcfgEnumType {
	return RegisterBaudFieldMatcfgEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterBaudFieldMatcfgMask) >> RegisterBaudFieldMatcfgShift)
}

// SetMatcfg Match Configuration
func (r *RegisterBaudType) SetMatcfg(value RegisterBaudFieldMatcfgEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBaudFieldMatcfgMask)|(uint32(value)<<RegisterBaudFieldMatcfgShift))
}

type RegisterBaudFieldRidmaeEnumType bool

const (
	// RegisterBaudFieldRidmaeEnumRidmae_0 DMA request disabled.
	RegisterBaudFieldRidmaeEnumRidmae_0 RegisterBaudFieldRidmaeEnumType = false

	// RegisterBaudFieldRidmaeEnumRidmae_1 DMA request enabled.
	RegisterBaudFieldRidmaeEnumRidmae_1 RegisterBaudFieldRidmaeEnumType = true

	RegisterBaudFieldRidmaeShift = 20
	RegisterBaudFieldRidmaeMask  = 0x100000
)

// GetRidmae Receiver Idle DMA Enable
func (r *RegisterBaudType) GetRidmae() RegisterBaudFieldRidmaeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBaudFieldRidmaeMask) != 0
}

// SetRidmae Receiver Idle DMA Enable
func (r *RegisterBaudType) SetRidmae(value RegisterBaudFieldRidmaeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBaudFieldRidmaeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBaudFieldRidmaeMask)
	}
}

type RegisterBaudFieldRdmaeEnumType bool

const (
	// RegisterBaudFieldRdmaeEnumRdmae_0 DMA request disabled.
	RegisterBaudFieldRdmaeEnumRdmae_0 RegisterBaudFieldRdmaeEnumType = false

	// RegisterBaudFieldRdmaeEnumRdmae_1 DMA request enabled.
	RegisterBaudFieldRdmaeEnumRdmae_1 RegisterBaudFieldRdmaeEnumType = true

	RegisterBaudFieldRdmaeShift = 21
	RegisterBaudFieldRdmaeMask  = 0x200000
)

// GetRdmae Receiver Full DMA Enable
func (r *RegisterBaudType) GetRdmae() RegisterBaudFieldRdmaeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBaudFieldRdmaeMask) != 0
}

// SetRdmae Receiver Full DMA Enable
func (r *RegisterBaudType) SetRdmae(value RegisterBaudFieldRdmaeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBaudFieldRdmaeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBaudFieldRdmaeMask)
	}
}

type RegisterBaudFieldTdmaeEnumType bool

const (
	// RegisterBaudFieldTdmaeEnumTdmae_0 DMA request disabled.
	RegisterBaudFieldTdmaeEnumTdmae_0 RegisterBaudFieldTdmaeEnumType = false

	// RegisterBaudFieldTdmaeEnumTdmae_1 DMA request enabled.
	RegisterBaudFieldTdmaeEnumTdmae_1 RegisterBaudFieldTdmaeEnumType = true

	RegisterBaudFieldTdmaeShift = 23
	RegisterBaudFieldTdmaeMask  = 0x800000
)

// GetTdmae Transmitter DMA Enable
func (r *RegisterBaudType) GetTdmae() RegisterBaudFieldTdmaeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBaudFieldTdmaeMask) != 0
}

// SetTdmae Transmitter DMA Enable
func (r *RegisterBaudType) SetTdmae(value RegisterBaudFieldTdmaeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBaudFieldTdmaeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBaudFieldTdmaeMask)
	}
}

type RegisterBaudFieldOsrEnumType uint8

const (
	// RegisterBaudFieldOsrEnumOsr_0 Writing 0 to this field will result in an oversampling ratio of 16
	RegisterBaudFieldOsrEnumOsr_0 RegisterBaudFieldOsrEnumType = 0x0

	// RegisterBaudFieldOsrEnumOsr_3 Oversampling ratio of 4, requires BOTHEDGE to be set.
	RegisterBaudFieldOsrEnumOsr_3 RegisterBaudFieldOsrEnumType = 0x3

	// RegisterBaudFieldOsrEnumOsr_4 Oversampling ratio of 5, requires BOTHEDGE to be set.
	RegisterBaudFieldOsrEnumOsr_4 RegisterBaudFieldOsrEnumType = 0x4

	// RegisterBaudFieldOsrEnumOsr_5 Oversampling ratio of 6, requires BOTHEDGE to be set.
	RegisterBaudFieldOsrEnumOsr_5 RegisterBaudFieldOsrEnumType = 0x5

	// RegisterBaudFieldOsrEnumOsr_6 Oversampling ratio of 7, requires BOTHEDGE to be set.
	RegisterBaudFieldOsrEnumOsr_6 RegisterBaudFieldOsrEnumType = 0x6

	// RegisterBaudFieldOsrEnumOsr_7 Oversampling ratio of 8.
	RegisterBaudFieldOsrEnumOsr_7 RegisterBaudFieldOsrEnumType = 0x7

	// RegisterBaudFieldOsrEnumOsr_8 Oversampling ratio of 9.
	RegisterBaudFieldOsrEnumOsr_8 RegisterBaudFieldOsrEnumType = 0x8

	// RegisterBaudFieldOsrEnumOsr_9 Oversampling ratio of 10.
	RegisterBaudFieldOsrEnumOsr_9 RegisterBaudFieldOsrEnumType = 0x9

	// RegisterBaudFieldOsrEnumOsr_10 Oversampling ratio of 11.
	RegisterBaudFieldOsrEnumOsr_10 RegisterBaudFieldOsrEnumType = 0xa

	// RegisterBaudFieldOsrEnumOsr_11 Oversampling ratio of 12.
	RegisterBaudFieldOsrEnumOsr_11 RegisterBaudFieldOsrEnumType = 0xb

	// RegisterBaudFieldOsrEnumOsr_12 Oversampling ratio of 13.
	RegisterBaudFieldOsrEnumOsr_12 RegisterBaudFieldOsrEnumType = 0xc

	// RegisterBaudFieldOsrEnumOsr_13 Oversampling ratio of 14.
	RegisterBaudFieldOsrEnumOsr_13 RegisterBaudFieldOsrEnumType = 0xd

	// RegisterBaudFieldOsrEnumOsr_14 Oversampling ratio of 15.
	RegisterBaudFieldOsrEnumOsr_14 RegisterBaudFieldOsrEnumType = 0xe

	// RegisterBaudFieldOsrEnumOsr_15 Oversampling ratio of 16.
	RegisterBaudFieldOsrEnumOsr_15 RegisterBaudFieldOsrEnumType = 0xf

	// RegisterBaudFieldOsrEnumOsr_16 Oversampling ratio of 17.
	RegisterBaudFieldOsrEnumOsr_16 RegisterBaudFieldOsrEnumType = 0x10

	// RegisterBaudFieldOsrEnumOsr_17 Oversampling ratio of 18.
	RegisterBaudFieldOsrEnumOsr_17 RegisterBaudFieldOsrEnumType = 0x11

	// RegisterBaudFieldOsrEnumOsr_18 Oversampling ratio of 19.
	RegisterBaudFieldOsrEnumOsr_18 RegisterBaudFieldOsrEnumType = 0x12

	// RegisterBaudFieldOsrEnumOsr_19 Oversampling ratio of 20.
	RegisterBaudFieldOsrEnumOsr_19 RegisterBaudFieldOsrEnumType = 0x13

	// RegisterBaudFieldOsrEnumOsr_20 Oversampling ratio of 21.
	RegisterBaudFieldOsrEnumOsr_20 RegisterBaudFieldOsrEnumType = 0x14

	// RegisterBaudFieldOsrEnumOsr_21 Oversampling ratio of 22.
	RegisterBaudFieldOsrEnumOsr_21 RegisterBaudFieldOsrEnumType = 0x15

	// RegisterBaudFieldOsrEnumOsr_22 Oversampling ratio of 23.
	RegisterBaudFieldOsrEnumOsr_22 RegisterBaudFieldOsrEnumType = 0x16

	// RegisterBaudFieldOsrEnumOsr_23 Oversampling ratio of 24.
	RegisterBaudFieldOsrEnumOsr_23 RegisterBaudFieldOsrEnumType = 0x17

	// RegisterBaudFieldOsrEnumOsr_24 Oversampling ratio of 25.
	RegisterBaudFieldOsrEnumOsr_24 RegisterBaudFieldOsrEnumType = 0x18

	// RegisterBaudFieldOsrEnumOsr_25 Oversampling ratio of 26.
	RegisterBaudFieldOsrEnumOsr_25 RegisterBaudFieldOsrEnumType = 0x19

	// RegisterBaudFieldOsrEnumOsr_26 Oversampling ratio of 27.
	RegisterBaudFieldOsrEnumOsr_26 RegisterBaudFieldOsrEnumType = 0x1a

	// RegisterBaudFieldOsrEnumOsr_27 Oversampling ratio of 28.
	RegisterBaudFieldOsrEnumOsr_27 RegisterBaudFieldOsrEnumType = 0x1b

	// RegisterBaudFieldOsrEnumOsr_28 Oversampling ratio of 29.
	RegisterBaudFieldOsrEnumOsr_28 RegisterBaudFieldOsrEnumType = 0x1c

	// RegisterBaudFieldOsrEnumOsr_29 Oversampling ratio of 30.
	RegisterBaudFieldOsrEnumOsr_29 RegisterBaudFieldOsrEnumType = 0x1d

	// RegisterBaudFieldOsrEnumOsr_30 Oversampling ratio of 31.
	RegisterBaudFieldOsrEnumOsr_30 RegisterBaudFieldOsrEnumType = 0x1e

	// RegisterBaudFieldOsrEnumOsr_31 Oversampling ratio of 32.
	RegisterBaudFieldOsrEnumOsr_31 RegisterBaudFieldOsrEnumType = 0x1f

	RegisterBaudFieldOsrShift = 24
	RegisterBaudFieldOsrMask  = 0x1f000000
)

// GetOsr Oversampling Ratio
func (r *RegisterBaudType) GetOsr() RegisterBaudFieldOsrEnumType {
	return RegisterBaudFieldOsrEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterBaudFieldOsrMask) >> RegisterBaudFieldOsrShift)
}

// SetOsr Oversampling Ratio
func (r *RegisterBaudType) SetOsr(value RegisterBaudFieldOsrEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBaudFieldOsrMask)|(uint32(value)<<RegisterBaudFieldOsrShift))
}

type RegisterBaudFieldM10EnumType bool

const (
	// RegisterBaudFieldM10EnumM10_0 Receiver and transmitter use 7-bit to 9-bit data characters.
	RegisterBaudFieldM10EnumM10_0 RegisterBaudFieldM10EnumType = false

	// RegisterBaudFieldM10EnumM10_1 Receiver and transmitter use 10-bit data characters.
	RegisterBaudFieldM10EnumM10_1 RegisterBaudFieldM10EnumType = true

	RegisterBaudFieldM10Shift = 29
	RegisterBaudFieldM10Mask  = 0x20000000
)

// GetM10 10-bit Mode select
func (r *RegisterBaudType) GetM10() RegisterBaudFieldM10EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBaudFieldM10Mask) != 0
}

// SetM10 10-bit Mode select
func (r *RegisterBaudType) SetM10(value RegisterBaudFieldM10EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBaudFieldM10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBaudFieldM10Mask)
	}
}

type RegisterBaudFieldMaen2EnumType bool

const (
	// RegisterBaudFieldMaen2EnumMaen2_0 Normal operation.
	RegisterBaudFieldMaen2EnumMaen2_0 RegisterBaudFieldMaen2EnumType = false

	// RegisterBaudFieldMaen2EnumMaen2_1 Enables automatic address matching or data matching mode for MATCH[MA2].
	RegisterBaudFieldMaen2EnumMaen2_1 RegisterBaudFieldMaen2EnumType = true

	RegisterBaudFieldMaen2Shift = 30
	RegisterBaudFieldMaen2Mask  = 0x40000000
)

// GetMaen2 Match Address Mode Enable 2
func (r *RegisterBaudType) GetMaen2() RegisterBaudFieldMaen2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBaudFieldMaen2Mask) != 0
}

// SetMaen2 Match Address Mode Enable 2
func (r *RegisterBaudType) SetMaen2(value RegisterBaudFieldMaen2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBaudFieldMaen2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBaudFieldMaen2Mask)
	}
}

type RegisterBaudFieldMaen1EnumType bool

const (
	// RegisterBaudFieldMaen1EnumMaen1_0 Normal operation.
	RegisterBaudFieldMaen1EnumMaen1_0 RegisterBaudFieldMaen1EnumType = false

	// RegisterBaudFieldMaen1EnumMaen1_1 Enables automatic address matching or data matching mode for MATCH[MA1].
	RegisterBaudFieldMaen1EnumMaen1_1 RegisterBaudFieldMaen1EnumType = true

	RegisterBaudFieldMaen1Shift = 31
	RegisterBaudFieldMaen1Mask  = 0x80000000
)

// GetMaen1 Match Address Mode Enable 1
func (r *RegisterBaudType) GetMaen1() RegisterBaudFieldMaen1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBaudFieldMaen1Mask) != 0
}

// SetMaen1 Match Address Mode Enable 1
func (r *RegisterBaudType) SetMaen1(value RegisterBaudFieldMaen1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBaudFieldMaen1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBaudFieldMaen1Mask)
	}
}

// RegisterStatType LPUART Status Register
type RegisterStatType uint32

func (r *RegisterStatType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStatType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterStatType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3e000000)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterStatType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3e000000)&^mask)
}

func (r *RegisterStatType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterStatFieldMa2fEnumType bool

const (
	// RegisterStatFieldMa2fEnumMa2f_0 Received data is not equal to MA2
	RegisterStatFieldMa2fEnumMa2f_0 RegisterStatFieldMa2fEnumType = false

	// RegisterStatFieldMa2fEnumMa2f_1 Received data is equal to MA2
	RegisterStatFieldMa2fEnumMa2f_1 RegisterStatFieldMa2fEnumType = true

	RegisterStatFieldMa2fShift = 14
	RegisterStatFieldMa2fMask  = 0x4000
)

// GetMa2f Match 2 Flag
func (r *RegisterStatType) GetMa2f() RegisterStatFieldMa2fEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldMa2fMask) != 0
}

// ClearMa2f Match 2 Flag
//
// ClearMa2f clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatType) ClearMa2f() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3e000000)|RegisterStatFieldMa2fMask)
}

type RegisterStatFieldMa1fEnumType bool

const (
	// RegisterStatFieldMa1fEnumMa1f_0 Received data is not equal to MA1
	RegisterStatFieldMa1fEnumMa1f_0 RegisterStatFieldMa1fEnumType = false

	// RegisterStatFieldMa1fEnumMa1f_1 Received data is equal to MA1
	RegisterStatFieldMa1fEnumMa1f_1 RegisterStatFieldMa1fEnumType = true

	RegisterStatFieldMa1fShift = 15
	RegisterStatFieldMa1fMask  = 0x8000
)

// GetMa1f Match 1 Flag
func (r *RegisterStatType) GetMa1f() RegisterStatFieldMa1fEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldMa1fMask) != 0
}

// ClearMa1f Match 1 Flag
//
// ClearMa1f clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatType) ClearMa1f() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3e000000)|RegisterStatFieldMa1fMask)
}

type RegisterStatFieldPfEnumType bool

const (
	// RegisterStatFieldPfEnumPf_0 No parity error.
	RegisterStatFieldPfEnumPf_0 RegisterStatFieldPfEnumType = false

	// RegisterStatFieldPfEnumPf_1 Parity error.
	RegisterStatFieldPfEnumPf_1 RegisterStatFieldPfEnumType = true

	RegisterStatFieldPfShift = 16
	RegisterStatFieldPfMask  = 0x10000
)

// GetPf Parity Error Flag
func (r *RegisterStatType) GetPf() RegisterStatFieldPfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldPfMask) != 0
}

// ClearPf Parity Error Flag
//
// ClearPf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatType) ClearPf() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3e000000)|RegisterStatFieldPfMask)
}

type RegisterStatFieldFeEnumType bool

const (
	// RegisterStatFieldFeEnumFe_0 No framing error detected. This does not guarantee the framing is correct.
	RegisterStatFieldFeEnumFe_0 RegisterStatFieldFeEnumType = false

	// RegisterStatFieldFeEnumFe_1 Framing error.
	RegisterStatFieldFeEnumFe_1 RegisterStatFieldFeEnumType = true

	RegisterStatFieldFeShift = 17
	RegisterStatFieldFeMask  = 0x20000
)

// GetFe Framing Error Flag
func (r *RegisterStatType) GetFe() RegisterStatFieldFeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldFeMask) != 0
}

// ClearFe Framing Error Flag
//
// ClearFe clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatType) ClearFe() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3e000000)|RegisterStatFieldFeMask)
}

type RegisterStatFieldNfEnumType bool

const (
	// RegisterStatFieldNfEnumNf_0 No noise detected.
	RegisterStatFieldNfEnumNf_0 RegisterStatFieldNfEnumType = false

	// RegisterStatFieldNfEnumNf_1 Noise detected in the received character in the DATA register.
	RegisterStatFieldNfEnumNf_1 RegisterStatFieldNfEnumType = true

	RegisterStatFieldNfShift = 18
	RegisterStatFieldNfMask  = 0x40000
)

// GetNf Noise Flag
func (r *RegisterStatType) GetNf() RegisterStatFieldNfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldNfMask) != 0
}

// ClearNf Noise Flag
//
// ClearNf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatType) ClearNf() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3e000000)|RegisterStatFieldNfMask)
}

type RegisterStatFieldOrEnumType bool

const (
	// RegisterStatFieldOrEnumOr_0 No overrun.
	RegisterStatFieldOrEnumOr_0 RegisterStatFieldOrEnumType = false

	// RegisterStatFieldOrEnumOr_1 Receive overrun (new LPUART data lost).
	RegisterStatFieldOrEnumOr_1 RegisterStatFieldOrEnumType = true

	RegisterStatFieldOrShift = 19
	RegisterStatFieldOrMask  = 0x80000
)

// GetOr Receiver Overrun Flag
func (r *RegisterStatType) GetOr() RegisterStatFieldOrEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldOrMask) != 0
}

// ClearOr Receiver Overrun Flag
//
// ClearOr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatType) ClearOr() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3e000000)|RegisterStatFieldOrMask)
}

type RegisterStatFieldIdleEnumType bool

const (
	// RegisterStatFieldIdleEnumIdle_0 No idle line detected.
	RegisterStatFieldIdleEnumIdle_0 RegisterStatFieldIdleEnumType = false

	// RegisterStatFieldIdleEnumIdle_1 Idle line was detected.
	RegisterStatFieldIdleEnumIdle_1 RegisterStatFieldIdleEnumType = true

	RegisterStatFieldIdleShift = 20
	RegisterStatFieldIdleMask  = 0x100000
)

// GetIdle Idle Line Flag
func (r *RegisterStatType) GetIdle() RegisterStatFieldIdleEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldIdleMask) != 0
}

// ClearIdle Idle Line Flag
//
// ClearIdle clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatType) ClearIdle() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3e000000)|RegisterStatFieldIdleMask)
}

type RegisterStatFieldRdrfEnumType bool

const (
	// RegisterStatFieldRdrfEnumRdrf_0 Receive data buffer empty.
	RegisterStatFieldRdrfEnumRdrf_0 RegisterStatFieldRdrfEnumType = false

	// RegisterStatFieldRdrfEnumRdrf_1 Receive data buffer full.
	RegisterStatFieldRdrfEnumRdrf_1 RegisterStatFieldRdrfEnumType = true

	RegisterStatFieldRdrfShift = 21
	RegisterStatFieldRdrfMask  = 0x200000
)

// GetRdrf Receive Data Register Full Flag
func (r *RegisterStatType) GetRdrf() RegisterStatFieldRdrfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldRdrfMask) != 0
}

type RegisterStatFieldTcEnumType bool

const (
	// RegisterStatFieldTcEnumTc_0 Transmitter active (sending data, a preamble, or a break).
	RegisterStatFieldTcEnumTc_0 RegisterStatFieldTcEnumType = false

	// RegisterStatFieldTcEnumTc_1 Transmitter idle (transmission activity complete).
	RegisterStatFieldTcEnumTc_1 RegisterStatFieldTcEnumType = true

	RegisterStatFieldTcShift = 22
	RegisterStatFieldTcMask  = 0x400000
)

// GetTc Transmission Complete Flag
func (r *RegisterStatType) GetTc() RegisterStatFieldTcEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldTcMask) != 0
}

type RegisterStatFieldTdreEnumType bool

const (
	// RegisterStatFieldTdreEnumTdre_0 Transmit data buffer full.
	RegisterStatFieldTdreEnumTdre_0 RegisterStatFieldTdreEnumType = false

	// RegisterStatFieldTdreEnumTdre_1 Transmit data buffer empty.
	RegisterStatFieldTdreEnumTdre_1 RegisterStatFieldTdreEnumType = true

	RegisterStatFieldTdreShift = 23
	RegisterStatFieldTdreMask  = 0x800000
)

// GetTdre Transmit Data Register Empty Flag
func (r *RegisterStatType) GetTdre() RegisterStatFieldTdreEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldTdreMask) != 0
}

type RegisterStatFieldRafEnumType bool

const (
	// RegisterStatFieldRafEnumRaf_0 LPUART receiver idle waiting for a start bit.
	RegisterStatFieldRafEnumRaf_0 RegisterStatFieldRafEnumType = false

	// RegisterStatFieldRafEnumRaf_1 LPUART receiver active (RXD input not idle).
	RegisterStatFieldRafEnumRaf_1 RegisterStatFieldRafEnumType = true

	RegisterStatFieldRafShift = 24
	RegisterStatFieldRafMask  = 0x1000000
)

// GetRaf Receiver Active Flag
func (r *RegisterStatType) GetRaf() RegisterStatFieldRafEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldRafMask) != 0
}

type RegisterStatFieldLbkdeEnumType bool

const (
	// RegisterStatFieldLbkdeEnumLbkde_0 LIN break detect is disabled, normal break character can be detected.
	RegisterStatFieldLbkdeEnumLbkde_0 RegisterStatFieldLbkdeEnumType = false

	// RegisterStatFieldLbkdeEnumLbkde_1 LIN break detect is enabled. LIN break character is detected at length of 11 bit times (if M = 0) or 12 (if M = 1) or 13 (M10 = 1).
	RegisterStatFieldLbkdeEnumLbkde_1 RegisterStatFieldLbkdeEnumType = true

	RegisterStatFieldLbkdeShift = 25
	RegisterStatFieldLbkdeMask  = 0x2000000
)

// GetLbkde LIN Break Detection Enable
func (r *RegisterStatType) GetLbkde() RegisterStatFieldLbkdeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldLbkdeMask) != 0
}

// SetLbkde LIN Break Detection Enable
func (r *RegisterStatType) SetLbkde(value RegisterStatFieldLbkdeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3c000000)|RegisterStatFieldLbkdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3c000000)&^RegisterStatFieldLbkdeMask)
	}
}

type RegisterStatFieldBrk13EnumType bool

const (
	// RegisterStatFieldBrk13EnumBrk13_0 Break character is transmitted with length of 9 to 13 bit times.
	RegisterStatFieldBrk13EnumBrk13_0 RegisterStatFieldBrk13EnumType = false

	// RegisterStatFieldBrk13EnumBrk13_1 Break character is transmitted with length of 12 to 15 bit times.
	RegisterStatFieldBrk13EnumBrk13_1 RegisterStatFieldBrk13EnumType = true

	RegisterStatFieldBrk13Shift = 26
	RegisterStatFieldBrk13Mask  = 0x4000000
)

// GetBrk13 Break Character Generation Length
func (r *RegisterStatType) GetBrk13() RegisterStatFieldBrk13EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldBrk13Mask) != 0
}

// SetBrk13 Break Character Generation Length
func (r *RegisterStatType) SetBrk13(value RegisterStatFieldBrk13EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3a000000)|RegisterStatFieldBrk13Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3a000000)&^RegisterStatFieldBrk13Mask)
	}
}

type RegisterStatFieldRwuidEnumType bool

const (
	// RegisterStatFieldRwuidEnumRwuid_0 During receive standby state (RWU = 1), the IDLE bit does not get set upon detection of an idle character. During address match wakeup, the IDLE bit does not set when an address does not match.
	RegisterStatFieldRwuidEnumRwuid_0 RegisterStatFieldRwuidEnumType = false

	// RegisterStatFieldRwuidEnumRwuid_1 During receive standby state (RWU = 1), the IDLE bit gets set upon detection of an idle character. During address match wakeup, the IDLE bit does set when an address does not match.
	RegisterStatFieldRwuidEnumRwuid_1 RegisterStatFieldRwuidEnumType = true

	RegisterStatFieldRwuidShift = 27
	RegisterStatFieldRwuidMask  = 0x8000000
)

// GetRwuid Receive Wake Up Idle Detect
func (r *RegisterStatType) GetRwuid() RegisterStatFieldRwuidEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldRwuidMask) != 0
}

// SetRwuid Receive Wake Up Idle Detect
func (r *RegisterStatType) SetRwuid(value RegisterStatFieldRwuidEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x36000000)|RegisterStatFieldRwuidMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x36000000)&^RegisterStatFieldRwuidMask)
	}
}

type RegisterStatFieldRxinvEnumType bool

const (
	// RegisterStatFieldRxinvEnumRxinv_0 Receive data not inverted.
	RegisterStatFieldRxinvEnumRxinv_0 RegisterStatFieldRxinvEnumType = false

	// RegisterStatFieldRxinvEnumRxinv_1 Receive data inverted.
	RegisterStatFieldRxinvEnumRxinv_1 RegisterStatFieldRxinvEnumType = true

	RegisterStatFieldRxinvShift = 28
	RegisterStatFieldRxinvMask  = 0x10000000
)

// GetRxinv Receive Data Inversion
func (r *RegisterStatType) GetRxinv() RegisterStatFieldRxinvEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldRxinvMask) != 0
}

// SetRxinv Receive Data Inversion
func (r *RegisterStatType) SetRxinv(value RegisterStatFieldRxinvEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x2e000000)|RegisterStatFieldRxinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x2e000000)&^RegisterStatFieldRxinvMask)
	}
}

type RegisterStatFieldMsbfEnumType bool

const (
	// RegisterStatFieldMsbfEnumMsbf_0 LSB (bit0) is the first bit that is transmitted following the start bit. Further, the first bit received after the start bit is identified as bit0.
	RegisterStatFieldMsbfEnumMsbf_0 RegisterStatFieldMsbfEnumType = false

	// RegisterStatFieldMsbfEnumMsbf_1 MSB (bit9, bit8, bit7 or bit6) is the first bit that is transmitted following the start bit depending on the setting of CTRL[M], CTRL[PE] and BAUD[M10]. Further, the first bit received after the start bit is identified as bit9, bit8, bit7 or bit6 depending on the setting of CTRL[M] and CTRL[PE].
	RegisterStatFieldMsbfEnumMsbf_1 RegisterStatFieldMsbfEnumType = true

	RegisterStatFieldMsbfShift = 29
	RegisterStatFieldMsbfMask  = 0x20000000
)

// GetMsbf MSB First
func (r *RegisterStatType) GetMsbf() RegisterStatFieldMsbfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldMsbfMask) != 0
}

// SetMsbf MSB First
func (r *RegisterStatType) SetMsbf(value RegisterStatFieldMsbfEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1e000000)|RegisterStatFieldMsbfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1e000000)&^RegisterStatFieldMsbfMask)
	}
}

type RegisterStatFieldRxedgifEnumType bool

const (
	// RegisterStatFieldRxedgifEnumRxedgif_0 No active edge on the receive pin has occurred.
	RegisterStatFieldRxedgifEnumRxedgif_0 RegisterStatFieldRxedgifEnumType = false

	// RegisterStatFieldRxedgifEnumRxedgif_1 An active edge on the receive pin has occurred.
	RegisterStatFieldRxedgifEnumRxedgif_1 RegisterStatFieldRxedgifEnumType = true

	RegisterStatFieldRxedgifShift = 30
	RegisterStatFieldRxedgifMask  = 0x40000000
)

// GetRxedgif RXD Pin Active Edge Interrupt Flag
func (r *RegisterStatType) GetRxedgif() RegisterStatFieldRxedgifEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldRxedgifMask) != 0
}

// ClearRxedgif RXD Pin Active Edge Interrupt Flag
//
// ClearRxedgif clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatType) ClearRxedgif() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3e000000)|RegisterStatFieldRxedgifMask)
}

type RegisterStatFieldLbkdifEnumType bool

const (
	// RegisterStatFieldLbkdifEnumLbkdif_0 No LIN break character has been detected.
	RegisterStatFieldLbkdifEnumLbkdif_0 RegisterStatFieldLbkdifEnumType = false

	// RegisterStatFieldLbkdifEnumLbkdif_1 LIN break character has been detected.
	RegisterStatFieldLbkdifEnumLbkdif_1 RegisterStatFieldLbkdifEnumType = true

	RegisterStatFieldLbkdifShift = 31
	RegisterStatFieldLbkdifMask  = 0x80000000
)

// GetLbkdif LIN Break Detect Interrupt Flag
func (r *RegisterStatType) GetLbkdif() RegisterStatFieldLbkdifEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldLbkdifMask) != 0
}

// ClearLbkdif LIN Break Detect Interrupt Flag
//
// ClearLbkdif clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatType) ClearLbkdif() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3e000000)|RegisterStatFieldLbkdifMask)
}

// RegisterCtrlType LPUART Control Register
type RegisterCtrlType uint32

func (r *RegisterCtrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCtrlFieldPtEnumType bool

const (
	// RegisterCtrlFieldPtEnumPt_0 Even parity.
	RegisterCtrlFieldPtEnumPt_0 RegisterCtrlFieldPtEnumType = false

	// RegisterCtrlFieldPtEnumPt_1 Odd parity.
	RegisterCtrlFieldPtEnumPt_1 RegisterCtrlFieldPtEnumType = true

	RegisterCtrlFieldPtShift = 0
	RegisterCtrlFieldPtMask  = 0x1
)

// GetPt Parity Type
func (r *RegisterCtrlType) GetPt() RegisterCtrlFieldPtEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldPtMask) != 0
}

// SetPt Parity Type
func (r *RegisterCtrlType) SetPt(value RegisterCtrlFieldPtEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldPtMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldPtMask)
	}
}

type RegisterCtrlFieldPeEnumType bool

const (
	// RegisterCtrlFieldPeEnumPe_0 No hardware parity generation or checking.
	RegisterCtrlFieldPeEnumPe_0 RegisterCtrlFieldPeEnumType = false

	// RegisterCtrlFieldPeEnumPe_1 Parity enabled.
	RegisterCtrlFieldPeEnumPe_1 RegisterCtrlFieldPeEnumType = true

	RegisterCtrlFieldPeShift = 1
	RegisterCtrlFieldPeMask  = 0x2
)

// GetPe Parity Enable
func (r *RegisterCtrlType) GetPe() RegisterCtrlFieldPeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldPeMask) != 0
}

// SetPe Parity Enable
func (r *RegisterCtrlType) SetPe(value RegisterCtrlFieldPeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldPeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldPeMask)
	}
}

type RegisterCtrlFieldIltEnumType bool

const (
	// RegisterCtrlFieldIltEnumIlt_0 Idle character bit count starts after start bit.
	RegisterCtrlFieldIltEnumIlt_0 RegisterCtrlFieldIltEnumType = false

	// RegisterCtrlFieldIltEnumIlt_1 Idle character bit count starts after stop bit.
	RegisterCtrlFieldIltEnumIlt_1 RegisterCtrlFieldIltEnumType = true

	RegisterCtrlFieldIltShift = 2
	RegisterCtrlFieldIltMask  = 0x4
)

// GetIlt Idle Line Type Select
func (r *RegisterCtrlType) GetIlt() RegisterCtrlFieldIltEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldIltMask) != 0
}

// SetIlt Idle Line Type Select
func (r *RegisterCtrlType) SetIlt(value RegisterCtrlFieldIltEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldIltMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldIltMask)
	}
}

type RegisterCtrlFieldWakeEnumType bool

const (
	// RegisterCtrlFieldWakeEnumWake_0 Configures RWU for idle-line wakeup.
	RegisterCtrlFieldWakeEnumWake_0 RegisterCtrlFieldWakeEnumType = false

	// RegisterCtrlFieldWakeEnumWake_1 Configures RWU with address-mark wakeup.
	RegisterCtrlFieldWakeEnumWake_1 RegisterCtrlFieldWakeEnumType = true

	RegisterCtrlFieldWakeShift = 3
	RegisterCtrlFieldWakeMask  = 0x8
)

// GetWake Receiver Wakeup Method Select
func (r *RegisterCtrlType) GetWake() RegisterCtrlFieldWakeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldWakeMask) != 0
}

// SetWake Receiver Wakeup Method Select
func (r *RegisterCtrlType) SetWake(value RegisterCtrlFieldWakeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldWakeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldWakeMask)
	}
}

type RegisterCtrlFieldMEnumType bool

const (
	// RegisterCtrlFieldMEnumM_0 Receiver and transmitter use 8-bit data characters.
	RegisterCtrlFieldMEnumM_0 RegisterCtrlFieldMEnumType = false

	// RegisterCtrlFieldMEnumM_1 Receiver and transmitter use 9-bit data characters.
	RegisterCtrlFieldMEnumM_1 RegisterCtrlFieldMEnumType = true

	RegisterCtrlFieldMShift = 4
	RegisterCtrlFieldMMask  = 0x10
)

// GetM 9-Bit or 8-Bit Mode Select
func (r *RegisterCtrlType) GetM() RegisterCtrlFieldMEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldMMask) != 0
}

// SetM 9-Bit or 8-Bit Mode Select
func (r *RegisterCtrlType) SetM(value RegisterCtrlFieldMEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldMMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldMMask)
	}
}

type RegisterCtrlFieldRsrcEnumType bool

const (
	// RegisterCtrlFieldRsrcEnumRsrc_0 Provided LOOPS is set, RSRC is cleared, selects internal loop back mode and the LPUART does not use the RXD pin.
	RegisterCtrlFieldRsrcEnumRsrc_0 RegisterCtrlFieldRsrcEnumType = false

	// RegisterCtrlFieldRsrcEnumRsrc_1 Single-wire LPUART mode where the TXD pin is connected to the transmitter output and receiver input.
	RegisterCtrlFieldRsrcEnumRsrc_1 RegisterCtrlFieldRsrcEnumType = true

	RegisterCtrlFieldRsrcShift = 5
	RegisterCtrlFieldRsrcMask  = 0x20
)

// GetRsrc Receiver Source Select
func (r *RegisterCtrlType) GetRsrc() RegisterCtrlFieldRsrcEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldRsrcMask) != 0
}

// SetRsrc Receiver Source Select
func (r *RegisterCtrlType) SetRsrc(value RegisterCtrlFieldRsrcEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldRsrcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldRsrcMask)
	}
}

type RegisterCtrlFieldDozeenEnumType bool

const (
	// RegisterCtrlFieldDozeenEnumDozeen_0 LPUART is enabled in Doze mode.
	RegisterCtrlFieldDozeenEnumDozeen_0 RegisterCtrlFieldDozeenEnumType = false

	// RegisterCtrlFieldDozeenEnumDozeen_1 LPUART is disabled in Doze mode.
	RegisterCtrlFieldDozeenEnumDozeen_1 RegisterCtrlFieldDozeenEnumType = true

	RegisterCtrlFieldDozeenShift = 6
	RegisterCtrlFieldDozeenMask  = 0x40
)

// GetDozeen Doze Enable
func (r *RegisterCtrlType) GetDozeen() RegisterCtrlFieldDozeenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldDozeenMask) != 0
}

// SetDozeen Doze Enable
func (r *RegisterCtrlType) SetDozeen(value RegisterCtrlFieldDozeenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldDozeenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldDozeenMask)
	}
}

type RegisterCtrlFieldLoopsEnumType bool

const (
	// RegisterCtrlFieldLoopsEnumLoops_0 Normal operation - RXD and TXD use separate pins.
	RegisterCtrlFieldLoopsEnumLoops_0 RegisterCtrlFieldLoopsEnumType = false

	// RegisterCtrlFieldLoopsEnumLoops_1 Loop mode or single-wire mode where transmitter outputs are internally connected to receiver input (see RSRC bit).
	RegisterCtrlFieldLoopsEnumLoops_1 RegisterCtrlFieldLoopsEnumType = true

	RegisterCtrlFieldLoopsShift = 7
	RegisterCtrlFieldLoopsMask  = 0x80
)

// GetLoops Loop Mode Select
func (r *RegisterCtrlType) GetLoops() RegisterCtrlFieldLoopsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldLoopsMask) != 0
}

// SetLoops Loop Mode Select
func (r *RegisterCtrlType) SetLoops(value RegisterCtrlFieldLoopsEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldLoopsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldLoopsMask)
	}
}

type RegisterCtrlFieldIdlecfgEnumType uint8

const (
	// RegisterCtrlFieldIdlecfgEnumIdlecfg_0 1 idle character
	RegisterCtrlFieldIdlecfgEnumIdlecfg_0 RegisterCtrlFieldIdlecfgEnumType = 0x0

	// RegisterCtrlFieldIdlecfgEnumIdlecfg_1 2 idle characters
	RegisterCtrlFieldIdlecfgEnumIdlecfg_1 RegisterCtrlFieldIdlecfgEnumType = 0x1

	// RegisterCtrlFieldIdlecfgEnumIdlecfg_2 4 idle characters
	RegisterCtrlFieldIdlecfgEnumIdlecfg_2 RegisterCtrlFieldIdlecfgEnumType = 0x2

	// RegisterCtrlFieldIdlecfgEnumIdlecfg_3 8 idle characters
	RegisterCtrlFieldIdlecfgEnumIdlecfg_3 RegisterCtrlFieldIdlecfgEnumType = 0x3

	// RegisterCtrlFieldIdlecfgEnumIdlecfg_4 16 idle characters
	RegisterCtrlFieldIdlecfgEnumIdlecfg_4 RegisterCtrlFieldIdlecfgEnumType = 0x4

	// RegisterCtrlFieldIdlecfgEnumIdlecfg_5 32 idle characters
	RegisterCtrlFieldIdlecfgEnumIdlecfg_5 RegisterCtrlFieldIdlecfgEnumType = 0x5

	// RegisterCtrlFieldIdlecfgEnumIdlecfg_6 64 idle characters
	RegisterCtrlFieldIdlecfgEnumIdlecfg_6 RegisterCtrlFieldIdlecfgEnumType = 0x6

	// RegisterCtrlFieldIdlecfgEnumIdlecfg_7 128 idle characters
	RegisterCtrlFieldIdlecfgEnumIdlecfg_7 RegisterCtrlFieldIdlecfgEnumType = 0x7

	RegisterCtrlFieldIdlecfgShift = 8
	RegisterCtrlFieldIdlecfgMask  = 0x700
)

// GetIdlecfg Idle Configuration
func (r *RegisterCtrlType) GetIdlecfg() RegisterCtrlFieldIdlecfgEnumType {
	return RegisterCtrlFieldIdlecfgEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldIdlecfgMask) >> RegisterCtrlFieldIdlecfgShift)
}

// SetIdlecfg Idle Configuration
func (r *RegisterCtrlType) SetIdlecfg(value RegisterCtrlFieldIdlecfgEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldIdlecfgMask)|(uint32(value)<<RegisterCtrlFieldIdlecfgShift))
}

type RegisterCtrlFieldM7EnumType bool

const (
	// RegisterCtrlFieldM7EnumM7_0 Receiver and transmitter use 8-bit to 10-bit data characters.
	RegisterCtrlFieldM7EnumM7_0 RegisterCtrlFieldM7EnumType = false

	// RegisterCtrlFieldM7EnumM7_1 Receiver and transmitter use 7-bit data characters.
	RegisterCtrlFieldM7EnumM7_1 RegisterCtrlFieldM7EnumType = true

	RegisterCtrlFieldM7Shift = 11
	RegisterCtrlFieldM7Mask  = 0x800
)

// GetM7 7-Bit Mode Select
func (r *RegisterCtrlType) GetM7() RegisterCtrlFieldM7EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldM7Mask) != 0
}

// SetM7 7-Bit Mode Select
func (r *RegisterCtrlType) SetM7(value RegisterCtrlFieldM7EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldM7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldM7Mask)
	}
}

type RegisterCtrlFieldMa2ieEnumType bool

const (
	// RegisterCtrlFieldMa2ieEnumMa2ie_0 MA2F interrupt disabled
	RegisterCtrlFieldMa2ieEnumMa2ie_0 RegisterCtrlFieldMa2ieEnumType = false

	// RegisterCtrlFieldMa2ieEnumMa2ie_1 MA2F interrupt enabled
	RegisterCtrlFieldMa2ieEnumMa2ie_1 RegisterCtrlFieldMa2ieEnumType = true

	RegisterCtrlFieldMa2ieShift = 14
	RegisterCtrlFieldMa2ieMask  = 0x4000
)

// GetMa2ie Match 2 Interrupt Enable
func (r *RegisterCtrlType) GetMa2ie() RegisterCtrlFieldMa2ieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldMa2ieMask) != 0
}

// SetMa2ie Match 2 Interrupt Enable
func (r *RegisterCtrlType) SetMa2ie(value RegisterCtrlFieldMa2ieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldMa2ieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldMa2ieMask)
	}
}

type RegisterCtrlFieldMa1ieEnumType bool

const (
	// RegisterCtrlFieldMa1ieEnumMa1ie_0 MA1F interrupt disabled
	RegisterCtrlFieldMa1ieEnumMa1ie_0 RegisterCtrlFieldMa1ieEnumType = false

	// RegisterCtrlFieldMa1ieEnumMa1ie_1 MA1F interrupt enabled
	RegisterCtrlFieldMa1ieEnumMa1ie_1 RegisterCtrlFieldMa1ieEnumType = true

	RegisterCtrlFieldMa1ieShift = 15
	RegisterCtrlFieldMa1ieMask  = 0x8000
)

// GetMa1ie Match 1 Interrupt Enable
func (r *RegisterCtrlType) GetMa1ie() RegisterCtrlFieldMa1ieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldMa1ieMask) != 0
}

// SetMa1ie Match 1 Interrupt Enable
func (r *RegisterCtrlType) SetMa1ie(value RegisterCtrlFieldMa1ieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldMa1ieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldMa1ieMask)
	}
}

type RegisterCtrlFieldSbkEnumType bool

const (
	// RegisterCtrlFieldSbkEnumSbk_0 Normal transmitter operation.
	RegisterCtrlFieldSbkEnumSbk_0 RegisterCtrlFieldSbkEnumType = false

	// RegisterCtrlFieldSbkEnumSbk_1 Queue break character(s) to be sent.
	RegisterCtrlFieldSbkEnumSbk_1 RegisterCtrlFieldSbkEnumType = true

	RegisterCtrlFieldSbkShift = 16
	RegisterCtrlFieldSbkMask  = 0x10000
)

// GetSbk Send Break
func (r *RegisterCtrlType) GetSbk() RegisterCtrlFieldSbkEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSbkMask) != 0
}

// SetSbk Send Break
func (r *RegisterCtrlType) SetSbk(value RegisterCtrlFieldSbkEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldSbkMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldSbkMask)
	}
}

type RegisterCtrlFieldRwuEnumType bool

const (
	// RegisterCtrlFieldRwuEnumRwu_0 Normal receiver operation.
	RegisterCtrlFieldRwuEnumRwu_0 RegisterCtrlFieldRwuEnumType = false

	// RegisterCtrlFieldRwuEnumRwu_1 LPUART receiver in standby waiting for wakeup condition.
	RegisterCtrlFieldRwuEnumRwu_1 RegisterCtrlFieldRwuEnumType = true

	RegisterCtrlFieldRwuShift = 17
	RegisterCtrlFieldRwuMask  = 0x20000
)

// GetRwu Receiver Wakeup Control
func (r *RegisterCtrlType) GetRwu() RegisterCtrlFieldRwuEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldRwuMask) != 0
}

// SetRwu Receiver Wakeup Control
func (r *RegisterCtrlType) SetRwu(value RegisterCtrlFieldRwuEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldRwuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldRwuMask)
	}
}

type RegisterCtrlFieldReEnumType bool

const (
	// RegisterCtrlFieldReEnumRe_0 Receiver disabled.
	RegisterCtrlFieldReEnumRe_0 RegisterCtrlFieldReEnumType = false

	// RegisterCtrlFieldReEnumRe_1 Receiver enabled.
	RegisterCtrlFieldReEnumRe_1 RegisterCtrlFieldReEnumType = true

	RegisterCtrlFieldReShift = 18
	RegisterCtrlFieldReMask  = 0x40000
)

// GetRe Receiver Enable
func (r *RegisterCtrlType) GetRe() RegisterCtrlFieldReEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldReMask) != 0
}

// SetRe Receiver Enable
func (r *RegisterCtrlType) SetRe(value RegisterCtrlFieldReEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldReMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldReMask)
	}
}

type RegisterCtrlFieldTeEnumType bool

const (
	// RegisterCtrlFieldTeEnumTe_0 Transmitter disabled.
	RegisterCtrlFieldTeEnumTe_0 RegisterCtrlFieldTeEnumType = false

	// RegisterCtrlFieldTeEnumTe_1 Transmitter enabled.
	RegisterCtrlFieldTeEnumTe_1 RegisterCtrlFieldTeEnumType = true

	RegisterCtrlFieldTeShift = 19
	RegisterCtrlFieldTeMask  = 0x80000
)

// GetTe Transmitter Enable
func (r *RegisterCtrlType) GetTe() RegisterCtrlFieldTeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldTeMask) != 0
}

// SetTe Transmitter Enable
func (r *RegisterCtrlType) SetTe(value RegisterCtrlFieldTeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldTeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldTeMask)
	}
}

type RegisterCtrlFieldIlieEnumType bool

const (
	// RegisterCtrlFieldIlieEnumIlie_0 Hardware interrupts from IDLE disabled; use polling.
	RegisterCtrlFieldIlieEnumIlie_0 RegisterCtrlFieldIlieEnumType = false

	// RegisterCtrlFieldIlieEnumIlie_1 Hardware interrupt requested when IDLE flag is 1.
	RegisterCtrlFieldIlieEnumIlie_1 RegisterCtrlFieldIlieEnumType = true

	RegisterCtrlFieldIlieShift = 20
	RegisterCtrlFieldIlieMask  = 0x100000
)

// GetIlie Idle Line Interrupt Enable
func (r *RegisterCtrlType) GetIlie() RegisterCtrlFieldIlieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldIlieMask) != 0
}

// SetIlie Idle Line Interrupt Enable
func (r *RegisterCtrlType) SetIlie(value RegisterCtrlFieldIlieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldIlieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldIlieMask)
	}
}

type RegisterCtrlFieldRieEnumType bool

const (
	// RegisterCtrlFieldRieEnumRie_0 Hardware interrupts from RDRF disabled; use polling.
	RegisterCtrlFieldRieEnumRie_0 RegisterCtrlFieldRieEnumType = false

	// RegisterCtrlFieldRieEnumRie_1 Hardware interrupt requested when RDRF flag is 1.
	RegisterCtrlFieldRieEnumRie_1 RegisterCtrlFieldRieEnumType = true

	RegisterCtrlFieldRieShift = 21
	RegisterCtrlFieldRieMask  = 0x200000
)

// GetRie Receiver Interrupt Enable
func (r *RegisterCtrlType) GetRie() RegisterCtrlFieldRieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldRieMask) != 0
}

// SetRie Receiver Interrupt Enable
func (r *RegisterCtrlType) SetRie(value RegisterCtrlFieldRieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldRieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldRieMask)
	}
}

type RegisterCtrlFieldTcieEnumType bool

const (
	// RegisterCtrlFieldTcieEnumTcie_0 Hardware interrupts from TC disabled; use polling.
	RegisterCtrlFieldTcieEnumTcie_0 RegisterCtrlFieldTcieEnumType = false

	// RegisterCtrlFieldTcieEnumTcie_1 Hardware interrupt requested when TC flag is 1.
	RegisterCtrlFieldTcieEnumTcie_1 RegisterCtrlFieldTcieEnumType = true

	RegisterCtrlFieldTcieShift = 22
	RegisterCtrlFieldTcieMask  = 0x400000
)

// GetTcie Transmission Complete Interrupt Enable for
func (r *RegisterCtrlType) GetTcie() RegisterCtrlFieldTcieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldTcieMask) != 0
}

// SetTcie Transmission Complete Interrupt Enable for
func (r *RegisterCtrlType) SetTcie(value RegisterCtrlFieldTcieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldTcieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldTcieMask)
	}
}

type RegisterCtrlFieldTieEnumType bool

const (
	// RegisterCtrlFieldTieEnumTie_0 Hardware interrupts from TDRE disabled; use polling.
	RegisterCtrlFieldTieEnumTie_0 RegisterCtrlFieldTieEnumType = false

	// RegisterCtrlFieldTieEnumTie_1 Hardware interrupt requested when TDRE flag is 1.
	RegisterCtrlFieldTieEnumTie_1 RegisterCtrlFieldTieEnumType = true

	RegisterCtrlFieldTieShift = 23
	RegisterCtrlFieldTieMask  = 0x800000
)

// GetTie Transmit Interrupt Enable
func (r *RegisterCtrlType) GetTie() RegisterCtrlFieldTieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldTieMask) != 0
}

// SetTie Transmit Interrupt Enable
func (r *RegisterCtrlType) SetTie(value RegisterCtrlFieldTieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldTieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldTieMask)
	}
}

type RegisterCtrlFieldPeieEnumType bool

const (
	// RegisterCtrlFieldPeieEnumPeie_0 PF interrupts disabled; use polling).
	RegisterCtrlFieldPeieEnumPeie_0 RegisterCtrlFieldPeieEnumType = false

	// RegisterCtrlFieldPeieEnumPeie_1 Hardware interrupt requested when PF is set.
	RegisterCtrlFieldPeieEnumPeie_1 RegisterCtrlFieldPeieEnumType = true

	RegisterCtrlFieldPeieShift = 24
	RegisterCtrlFieldPeieMask  = 0x1000000
)

// GetPeie Parity Error Interrupt Enable
func (r *RegisterCtrlType) GetPeie() RegisterCtrlFieldPeieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldPeieMask) != 0
}

// SetPeie Parity Error Interrupt Enable
func (r *RegisterCtrlType) SetPeie(value RegisterCtrlFieldPeieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldPeieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldPeieMask)
	}
}

type RegisterCtrlFieldFeieEnumType bool

const (
	// RegisterCtrlFieldFeieEnumFeie_0 FE interrupts disabled; use polling.
	RegisterCtrlFieldFeieEnumFeie_0 RegisterCtrlFieldFeieEnumType = false

	// RegisterCtrlFieldFeieEnumFeie_1 Hardware interrupt requested when FE is set.
	RegisterCtrlFieldFeieEnumFeie_1 RegisterCtrlFieldFeieEnumType = true

	RegisterCtrlFieldFeieShift = 25
	RegisterCtrlFieldFeieMask  = 0x2000000
)

// GetFeie Framing Error Interrupt Enable
func (r *RegisterCtrlType) GetFeie() RegisterCtrlFieldFeieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFeieMask) != 0
}

// SetFeie Framing Error Interrupt Enable
func (r *RegisterCtrlType) SetFeie(value RegisterCtrlFieldFeieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldFeieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldFeieMask)
	}
}

type RegisterCtrlFieldNeieEnumType bool

const (
	// RegisterCtrlFieldNeieEnumNeie_0 NF interrupts disabled; use polling.
	RegisterCtrlFieldNeieEnumNeie_0 RegisterCtrlFieldNeieEnumType = false

	// RegisterCtrlFieldNeieEnumNeie_1 Hardware interrupt requested when NF is set.
	RegisterCtrlFieldNeieEnumNeie_1 RegisterCtrlFieldNeieEnumType = true

	RegisterCtrlFieldNeieShift = 26
	RegisterCtrlFieldNeieMask  = 0x4000000
)

// GetNeie Noise Error Interrupt Enable
func (r *RegisterCtrlType) GetNeie() RegisterCtrlFieldNeieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldNeieMask) != 0
}

// SetNeie Noise Error Interrupt Enable
func (r *RegisterCtrlType) SetNeie(value RegisterCtrlFieldNeieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldNeieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldNeieMask)
	}
}

type RegisterCtrlFieldOrieEnumType bool

const (
	// RegisterCtrlFieldOrieEnumOrie_0 OR interrupts disabled; use polling.
	RegisterCtrlFieldOrieEnumOrie_0 RegisterCtrlFieldOrieEnumType = false

	// RegisterCtrlFieldOrieEnumOrie_1 Hardware interrupt requested when OR is set.
	RegisterCtrlFieldOrieEnumOrie_1 RegisterCtrlFieldOrieEnumType = true

	RegisterCtrlFieldOrieShift = 27
	RegisterCtrlFieldOrieMask  = 0x8000000
)

// GetOrie Overrun Interrupt Enable
func (r *RegisterCtrlType) GetOrie() RegisterCtrlFieldOrieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldOrieMask) != 0
}

// SetOrie Overrun Interrupt Enable
func (r *RegisterCtrlType) SetOrie(value RegisterCtrlFieldOrieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldOrieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldOrieMask)
	}
}

type RegisterCtrlFieldTxinvEnumType bool

const (
	// RegisterCtrlFieldTxinvEnumTxinv_0 Transmit data not inverted.
	RegisterCtrlFieldTxinvEnumTxinv_0 RegisterCtrlFieldTxinvEnumType = false

	// RegisterCtrlFieldTxinvEnumTxinv_1 Transmit data inverted.
	RegisterCtrlFieldTxinvEnumTxinv_1 RegisterCtrlFieldTxinvEnumType = true

	RegisterCtrlFieldTxinvShift = 28
	RegisterCtrlFieldTxinvMask  = 0x10000000
)

// GetTxinv Transmit Data Inversion
func (r *RegisterCtrlType) GetTxinv() RegisterCtrlFieldTxinvEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldTxinvMask) != 0
}

// SetTxinv Transmit Data Inversion
func (r *RegisterCtrlType) SetTxinv(value RegisterCtrlFieldTxinvEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldTxinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldTxinvMask)
	}
}

type RegisterCtrlFieldTxdirEnumType bool

const (
	// RegisterCtrlFieldTxdirEnumTxdir_0 TXD pin is an input in single-wire mode.
	RegisterCtrlFieldTxdirEnumTxdir_0 RegisterCtrlFieldTxdirEnumType = false

	// RegisterCtrlFieldTxdirEnumTxdir_1 TXD pin is an output in single-wire mode.
	RegisterCtrlFieldTxdirEnumTxdir_1 RegisterCtrlFieldTxdirEnumType = true

	RegisterCtrlFieldTxdirShift = 29
	RegisterCtrlFieldTxdirMask  = 0x20000000
)

// GetTxdir TXD Pin Direction in Single-Wire Mode
func (r *RegisterCtrlType) GetTxdir() RegisterCtrlFieldTxdirEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldTxdirMask) != 0
}

// SetTxdir TXD Pin Direction in Single-Wire Mode
func (r *RegisterCtrlType) SetTxdir(value RegisterCtrlFieldTxdirEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldTxdirMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldTxdirMask)
	}
}

const (
	RegisterCtrlFieldR9t8Shift = 30
	RegisterCtrlFieldR9t8Mask  = 0x40000000
)

// GetR9t8 Receive Bit 9 / Transmit Bit 8
func (r *RegisterCtrlType) GetR9t8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldR9t8Mask) != 0
}

// SetR9t8 Receive Bit 9 / Transmit Bit 8
func (r *RegisterCtrlType) SetR9t8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldR9t8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldR9t8Mask)
	}
}

const (
	RegisterCtrlFieldR8t9Shift = 31
	RegisterCtrlFieldR8t9Mask  = 0x80000000
)

// GetR8t9 Receive Bit 8 / Transmit Bit 9
func (r *RegisterCtrlType) GetR8t9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldR8t9Mask) != 0
}

// SetR8t9 Receive Bit 8 / Transmit Bit 9
func (r *RegisterCtrlType) SetR8t9(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldR8t9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldR8t9Mask)
	}
}

// RegisterDataType LPUART Data Register
type RegisterDataType uint32

func (r *RegisterDataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDataFieldR0t0Shift = 0
	RegisterDataFieldR0t0Mask  = 0x1
)

// GetR0t0 R0T0
func (r *RegisterDataType) GetR0t0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDataFieldR0t0Mask) != 0
}

// SetR0t0 R0T0
func (r *RegisterDataType) SetR0t0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDataFieldR0t0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDataFieldR0t0Mask)
	}
}

const (
	RegisterDataFieldR1t1Shift = 1
	RegisterDataFieldR1t1Mask  = 0x2
)

// GetR1t1 R1T1
func (r *RegisterDataType) GetR1t1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDataFieldR1t1Mask) != 0
}

// SetR1t1 R1T1
func (r *RegisterDataType) SetR1t1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDataFieldR1t1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDataFieldR1t1Mask)
	}
}

const (
	RegisterDataFieldR2t2Shift = 2
	RegisterDataFieldR2t2Mask  = 0x4
)

// GetR2t2 R2T2
func (r *RegisterDataType) GetR2t2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDataFieldR2t2Mask) != 0
}

// SetR2t2 R2T2
func (r *RegisterDataType) SetR2t2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDataFieldR2t2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDataFieldR2t2Mask)
	}
}

const (
	RegisterDataFieldR3t3Shift = 3
	RegisterDataFieldR3t3Mask  = 0x8
)

// GetR3t3 R3T3
func (r *RegisterDataType) GetR3t3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDataFieldR3t3Mask) != 0
}

// SetR3t3 R3T3
func (r *RegisterDataType) SetR3t3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDataFieldR3t3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDataFieldR3t3Mask)
	}
}

const (
	RegisterDataFieldR4t4Shift = 4
	RegisterDataFieldR4t4Mask  = 0x10
)

// GetR4t4 R4T4
func (r *RegisterDataType) GetR4t4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDataFieldR4t4Mask) != 0
}

// SetR4t4 R4T4
func (r *RegisterDataType) SetR4t4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDataFieldR4t4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDataFieldR4t4Mask)
	}
}

const (
	RegisterDataFieldR5t5Shift = 5
	RegisterDataFieldR5t5Mask  = 0x20
)

// GetR5t5 R5T5
func (r *RegisterDataType) GetR5t5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDataFieldR5t5Mask) != 0
}

// SetR5t5 R5T5
func (r *RegisterDataType) SetR5t5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDataFieldR5t5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDataFieldR5t5Mask)
	}
}

const (
	RegisterDataFieldR6t6Shift = 6
	RegisterDataFieldR6t6Mask  = 0x40
)

// GetR6t6 R6T6
func (r *RegisterDataType) GetR6t6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDataFieldR6t6Mask) != 0
}

// SetR6t6 R6T6
func (r *RegisterDataType) SetR6t6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDataFieldR6t6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDataFieldR6t6Mask)
	}
}

const (
	RegisterDataFieldR7t7Shift = 7
	RegisterDataFieldR7t7Mask  = 0x80
)

// GetR7t7 R7T7
func (r *RegisterDataType) GetR7t7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDataFieldR7t7Mask) != 0
}

// SetR7t7 R7T7
func (r *RegisterDataType) SetR7t7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDataFieldR7t7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDataFieldR7t7Mask)
	}
}

const (
	RegisterDataFieldR8t8Shift = 8
	RegisterDataFieldR8t8Mask  = 0x100
)

// GetR8t8 R8T8
func (r *RegisterDataType) GetR8t8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDataFieldR8t8Mask) != 0
}

// SetR8t8 R8T8
func (r *RegisterDataType) SetR8t8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDataFieldR8t8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDataFieldR8t8Mask)
	}
}

const (
	RegisterDataFieldR9t9Shift = 9
	RegisterDataFieldR9t9Mask  = 0x200
)

// GetR9t9 R9T9
func (r *RegisterDataType) GetR9t9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDataFieldR9t9Mask) != 0
}

// SetR9t9 R9T9
func (r *RegisterDataType) SetR9t9(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDataFieldR9t9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDataFieldR9t9Mask)
	}
}

type RegisterDataFieldIdlineEnumType bool

const (
	// RegisterDataFieldIdlineEnumIdline_0 Receiver was not idle before receiving this character.
	RegisterDataFieldIdlineEnumIdline_0 RegisterDataFieldIdlineEnumType = false

	// RegisterDataFieldIdlineEnumIdline_1 Receiver was idle before receiving this character.
	RegisterDataFieldIdlineEnumIdline_1 RegisterDataFieldIdlineEnumType = true

	RegisterDataFieldIdlineShift = 11
	RegisterDataFieldIdlineMask  = 0x800
)

// GetIdline Idle Line
func (r *RegisterDataType) GetIdline() RegisterDataFieldIdlineEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDataFieldIdlineMask) != 0
}

type RegisterDataFieldRxemptEnumType bool

const (
	// RegisterDataFieldRxemptEnumRxempt_0 Receive buffer contains valid data.
	RegisterDataFieldRxemptEnumRxempt_0 RegisterDataFieldRxemptEnumType = false

	// RegisterDataFieldRxemptEnumRxempt_1 Receive buffer is empty, data returned on read is not valid.
	RegisterDataFieldRxemptEnumRxempt_1 RegisterDataFieldRxemptEnumType = true

	RegisterDataFieldRxemptShift = 12
	RegisterDataFieldRxemptMask  = 0x1000
)

// GetRxempt Receive Buffer Empty
func (r *RegisterDataType) GetRxempt() RegisterDataFieldRxemptEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDataFieldRxemptMask) != 0
}

type RegisterDataFieldFretscEnumType bool

const (
	// RegisterDataFieldFretscEnumFretsc_0 The dataword was received without a frame error on read, or transmit a normal character on write.
	RegisterDataFieldFretscEnumFretsc_0 RegisterDataFieldFretscEnumType = false

	// RegisterDataFieldFretscEnumFretsc_1 The dataword was received with a frame error, or transmit an idle or break character on transmit.
	RegisterDataFieldFretscEnumFretsc_1 RegisterDataFieldFretscEnumType = true

	RegisterDataFieldFretscShift = 13
	RegisterDataFieldFretscMask  = 0x2000
)

// GetFretsc Frame Error / Transmit Special Character
func (r *RegisterDataType) GetFretsc() RegisterDataFieldFretscEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDataFieldFretscMask) != 0
}

// SetFretsc Frame Error / Transmit Special Character
func (r *RegisterDataType) SetFretsc(value RegisterDataFieldFretscEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDataFieldFretscMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDataFieldFretscMask)
	}
}

type RegisterDataFieldParityeEnumType bool

const (
	// RegisterDataFieldParityeEnumParitye_0 The dataword was received without a parity error.
	RegisterDataFieldParityeEnumParitye_0 RegisterDataFieldParityeEnumType = false

	// RegisterDataFieldParityeEnumParitye_1 The dataword was received with a parity error.
	RegisterDataFieldParityeEnumParitye_1 RegisterDataFieldParityeEnumType = true

	RegisterDataFieldParityeShift = 14
	RegisterDataFieldParityeMask  = 0x4000
)

// GetParitye PARITYE
func (r *RegisterDataType) GetParitye() RegisterDataFieldParityeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDataFieldParityeMask) != 0
}

type RegisterDataFieldNoisyEnumType bool

const (
	// RegisterDataFieldNoisyEnumNoisy_0 The dataword was received without noise.
	RegisterDataFieldNoisyEnumNoisy_0 RegisterDataFieldNoisyEnumType = false

	// RegisterDataFieldNoisyEnumNoisy_1 The data was received with noise.
	RegisterDataFieldNoisyEnumNoisy_1 RegisterDataFieldNoisyEnumType = true

	RegisterDataFieldNoisyShift = 15
	RegisterDataFieldNoisyMask  = 0x8000
)

// GetNoisy NOISY
func (r *RegisterDataType) GetNoisy() RegisterDataFieldNoisyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDataFieldNoisyMask) != 0
}

// RegisterMatchType LPUART Match Address Register
type RegisterMatchType uint32

func (r *RegisterMatchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMatchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMatchType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMatchType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMatchType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMatchFieldMa1Shift = 0
	RegisterMatchFieldMa1Mask  = 0x3ff
)

// GetMa1 Match Address 1
func (r *RegisterMatchType) GetMa1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterMatchFieldMa1Mask) >> RegisterMatchFieldMa1Shift)
}

// SetMa1 Match Address 1
func (r *RegisterMatchType) SetMa1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMatchFieldMa1Mask)|(uint32(value)<<RegisterMatchFieldMa1Shift))
}

const (
	RegisterMatchFieldMa2Shift = 16
	RegisterMatchFieldMa2Mask  = 0x3ff0000
)

// GetMa2 Match Address 2
func (r *RegisterMatchType) GetMa2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterMatchFieldMa2Mask) >> RegisterMatchFieldMa2Shift)
}

// SetMa2 Match Address 2
func (r *RegisterMatchType) SetMa2(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMatchFieldMa2Mask)|(uint32(value)<<RegisterMatchFieldMa2Shift))
}

// RegisterModirType LPUART Modem IrDA Register
type RegisterModirType uint32

func (r *RegisterModirType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterModirType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterModirType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterModirType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterModirType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterModirFieldTxctseEnumType bool

const (
	// RegisterModirFieldTxctseEnumTxctse_0 CTS has no effect on the transmitter.
	RegisterModirFieldTxctseEnumTxctse_0 RegisterModirFieldTxctseEnumType = false

	// RegisterModirFieldTxctseEnumTxctse_1 Enables clear-to-send operation. The transmitter checks the state of CTS each time it is ready to send a character. If CTS is asserted, the character is sent. If CTS is deasserted, the signal TXD remains in the mark state and transmission is delayed until CTS is asserted. Changes in CTS as a character is being sent do not affect its transmission.
	RegisterModirFieldTxctseEnumTxctse_1 RegisterModirFieldTxctseEnumType = true

	RegisterModirFieldTxctseShift = 0
	RegisterModirFieldTxctseMask  = 0x1
)

// GetTxctse Transmitter clear-to-send enable
func (r *RegisterModirType) GetTxctse() RegisterModirFieldTxctseEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterModirFieldTxctseMask) != 0
}

// SetTxctse Transmitter clear-to-send enable
func (r *RegisterModirType) SetTxctse(value RegisterModirFieldTxctseEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterModirFieldTxctseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterModirFieldTxctseMask)
	}
}

type RegisterModirFieldTxrtseEnumType bool

const (
	// RegisterModirFieldTxrtseEnumTxrtse_0 The transmitter has no effect on RTS.
	RegisterModirFieldTxrtseEnumTxrtse_0 RegisterModirFieldTxrtseEnumType = false

	// RegisterModirFieldTxrtseEnumTxrtse_1 When a character is placed into an empty transmitter data buffer , RTS asserts one bit time before the start bit is transmitted. RTS deasserts one bit time after all characters in the transmitter data buffer and shift register are completely sent, including the last stop bit.
	RegisterModirFieldTxrtseEnumTxrtse_1 RegisterModirFieldTxrtseEnumType = true

	RegisterModirFieldTxrtseShift = 1
	RegisterModirFieldTxrtseMask  = 0x2
)

// GetTxrtse Transmitter request-to-send enable
func (r *RegisterModirType) GetTxrtse() RegisterModirFieldTxrtseEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterModirFieldTxrtseMask) != 0
}

// SetTxrtse Transmitter request-to-send enable
func (r *RegisterModirType) SetTxrtse(value RegisterModirFieldTxrtseEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterModirFieldTxrtseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterModirFieldTxrtseMask)
	}
}

type RegisterModirFieldTxrtspolEnumType bool

const (
	// RegisterModirFieldTxrtspolEnumTxrtspol_0 Transmitter RTS is active low.
	RegisterModirFieldTxrtspolEnumTxrtspol_0 RegisterModirFieldTxrtspolEnumType = false

	// RegisterModirFieldTxrtspolEnumTxrtspol_1 Transmitter RTS is active high.
	RegisterModirFieldTxrtspolEnumTxrtspol_1 RegisterModirFieldTxrtspolEnumType = true

	RegisterModirFieldTxrtspolShift = 2
	RegisterModirFieldTxrtspolMask  = 0x4
)

// GetTxrtspol Transmitter request-to-send polarity
func (r *RegisterModirType) GetTxrtspol() RegisterModirFieldTxrtspolEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterModirFieldTxrtspolMask) != 0
}

// SetTxrtspol Transmitter request-to-send polarity
func (r *RegisterModirType) SetTxrtspol(value RegisterModirFieldTxrtspolEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterModirFieldTxrtspolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterModirFieldTxrtspolMask)
	}
}

type RegisterModirFieldRxrtseEnumType bool

const (
	// RegisterModirFieldRxrtseEnumRxrtse_0 The receiver has no effect on RTS.
	RegisterModirFieldRxrtseEnumRxrtse_0 RegisterModirFieldRxrtseEnumType = false

	// RegisterModirFieldRxrtseEnumRxrtse_1 RTS is deasserted if the receiver data register is full or a start bit has been detected that would cause the receiver data register to become full. RTS is asserted if the receiver data register is not full and has not detected a start bit that would cause the receiver data register to become full.
	RegisterModirFieldRxrtseEnumRxrtse_1 RegisterModirFieldRxrtseEnumType = true

	RegisterModirFieldRxrtseShift = 3
	RegisterModirFieldRxrtseMask  = 0x8
)

// GetRxrtse Receiver request-to-send enable
func (r *RegisterModirType) GetRxrtse() RegisterModirFieldRxrtseEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterModirFieldRxrtseMask) != 0
}

// SetRxrtse Receiver request-to-send enable
func (r *RegisterModirType) SetRxrtse(value RegisterModirFieldRxrtseEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterModirFieldRxrtseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterModirFieldRxrtseMask)
	}
}

type RegisterModirFieldTxctscEnumType bool

const (
	// RegisterModirFieldTxctscEnumTxctsc_0 CTS input is sampled at the start of each character.
	RegisterModirFieldTxctscEnumTxctsc_0 RegisterModirFieldTxctscEnumType = false

	// RegisterModirFieldTxctscEnumTxctsc_1 CTS input is sampled when the transmitter is idle.
	RegisterModirFieldTxctscEnumTxctsc_1 RegisterModirFieldTxctscEnumType = true

	RegisterModirFieldTxctscShift = 4
	RegisterModirFieldTxctscMask  = 0x10
)

// GetTxctsc Transmit CTS Configuration
func (r *RegisterModirType) GetTxctsc() RegisterModirFieldTxctscEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterModirFieldTxctscMask) != 0
}

// SetTxctsc Transmit CTS Configuration
func (r *RegisterModirType) SetTxctsc(value RegisterModirFieldTxctscEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterModirFieldTxctscMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterModirFieldTxctscMask)
	}
}

type RegisterModirFieldTxctssrcEnumType bool

const (
	// RegisterModirFieldTxctssrcEnumTxctssrc_0 CTS input is the CTS_B pin.
	RegisterModirFieldTxctssrcEnumTxctssrc_0 RegisterModirFieldTxctssrcEnumType = false

	// RegisterModirFieldTxctssrcEnumTxctssrc_1 CTS input is the inverted Receiver Match result.
	RegisterModirFieldTxctssrcEnumTxctssrc_1 RegisterModirFieldTxctssrcEnumType = true

	RegisterModirFieldTxctssrcShift = 5
	RegisterModirFieldTxctssrcMask  = 0x20
)

// GetTxctssrc Transmit CTS Source
func (r *RegisterModirType) GetTxctssrc() RegisterModirFieldTxctssrcEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterModirFieldTxctssrcMask) != 0
}

// SetTxctssrc Transmit CTS Source
func (r *RegisterModirType) SetTxctssrc(value RegisterModirFieldTxctssrcEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterModirFieldTxctssrcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterModirFieldTxctssrcMask)
	}
}

const (
	RegisterModirFieldRtswaterShift = 8
	RegisterModirFieldRtswaterMask  = 0x300
)

// GetRtswater Receive RTS Configuration
func (r *RegisterModirType) GetRtswater() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterModirFieldRtswaterMask) >> RegisterModirFieldRtswaterShift)
}

// SetRtswater Receive RTS Configuration
func (r *RegisterModirType) SetRtswater(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterModirFieldRtswaterMask)|(uint32(value)<<RegisterModirFieldRtswaterShift))
}

type RegisterModirFieldTnpEnumType uint8

const (
	// RegisterModirFieldTnpEnumTnp_0 1/OSR.
	RegisterModirFieldTnpEnumTnp_0 RegisterModirFieldTnpEnumType = 0x0

	// RegisterModirFieldTnpEnumTnp_1 2/OSR.
	RegisterModirFieldTnpEnumTnp_1 RegisterModirFieldTnpEnumType = 0x1

	// RegisterModirFieldTnpEnumTnp_2 3/OSR.
	RegisterModirFieldTnpEnumTnp_2 RegisterModirFieldTnpEnumType = 0x2

	// RegisterModirFieldTnpEnumTnp_3 4/OSR.
	RegisterModirFieldTnpEnumTnp_3 RegisterModirFieldTnpEnumType = 0x3

	RegisterModirFieldTnpShift = 16
	RegisterModirFieldTnpMask  = 0x30000
)

// GetTnp Transmitter narrow pulse
func (r *RegisterModirType) GetTnp() RegisterModirFieldTnpEnumType {
	return RegisterModirFieldTnpEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterModirFieldTnpMask) >> RegisterModirFieldTnpShift)
}

// SetTnp Transmitter narrow pulse
func (r *RegisterModirType) SetTnp(value RegisterModirFieldTnpEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterModirFieldTnpMask)|(uint32(value)<<RegisterModirFieldTnpShift))
}

type RegisterModirFieldIrenEnumType bool

const (
	// RegisterModirFieldIrenEnumIren_0 IR disabled.
	RegisterModirFieldIrenEnumIren_0 RegisterModirFieldIrenEnumType = false

	// RegisterModirFieldIrenEnumIren_1 IR enabled.
	RegisterModirFieldIrenEnumIren_1 RegisterModirFieldIrenEnumType = true

	RegisterModirFieldIrenShift = 18
	RegisterModirFieldIrenMask  = 0x40000
)

// GetIren Infrared enable
func (r *RegisterModirType) GetIren() RegisterModirFieldIrenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterModirFieldIrenMask) != 0
}

// SetIren Infrared enable
func (r *RegisterModirType) SetIren(value RegisterModirFieldIrenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterModirFieldIrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterModirFieldIrenMask)
	}
}

// RegisterFifoType LPUART FIFO Register
type RegisterFifoType uint32

func (r *RegisterFifoType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFifoType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterFifoType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdf88)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterFifoType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdf88)&^mask)
}

func (r *RegisterFifoType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterFifoFieldRxfifosizeEnumType uint8

const (
	// RegisterFifoFieldRxfifosizeEnumRxfifosize_0 Receive FIFO/Buffer depth = 1 dataword.
	RegisterFifoFieldRxfifosizeEnumRxfifosize_0 RegisterFifoFieldRxfifosizeEnumType = 0x0

	// RegisterFifoFieldRxfifosizeEnumRxfifosize_1 Receive FIFO/Buffer depth = 4 datawords.
	RegisterFifoFieldRxfifosizeEnumRxfifosize_1 RegisterFifoFieldRxfifosizeEnumType = 0x1

	// RegisterFifoFieldRxfifosizeEnumRxfifosize_2 Receive FIFO/Buffer depth = 8 datawords.
	RegisterFifoFieldRxfifosizeEnumRxfifosize_2 RegisterFifoFieldRxfifosizeEnumType = 0x2

	// RegisterFifoFieldRxfifosizeEnumRxfifosize_3 Receive FIFO/Buffer depth = 16 datawords.
	RegisterFifoFieldRxfifosizeEnumRxfifosize_3 RegisterFifoFieldRxfifosizeEnumType = 0x3

	// RegisterFifoFieldRxfifosizeEnumRxfifosize_4 Receive FIFO/Buffer depth = 32 datawords.
	RegisterFifoFieldRxfifosizeEnumRxfifosize_4 RegisterFifoFieldRxfifosizeEnumType = 0x4

	// RegisterFifoFieldRxfifosizeEnumRxfifosize_5 Receive FIFO/Buffer depth = 64 datawords.
	RegisterFifoFieldRxfifosizeEnumRxfifosize_5 RegisterFifoFieldRxfifosizeEnumType = 0x5

	// RegisterFifoFieldRxfifosizeEnumRxfifosize_6 Receive FIFO/Buffer depth = 128 datawords.
	RegisterFifoFieldRxfifosizeEnumRxfifosize_6 RegisterFifoFieldRxfifosizeEnumType = 0x6

	// RegisterFifoFieldRxfifosizeEnumRxfifosize_7 Receive FIFO/Buffer depth = 256 datawords.
	RegisterFifoFieldRxfifosizeEnumRxfifosize_7 RegisterFifoFieldRxfifosizeEnumType = 0x7

	RegisterFifoFieldRxfifosizeShift = 0
	RegisterFifoFieldRxfifosizeMask  = 0x7
)

// GetRxfifosize Receive FIFO Buffer Depth
func (r *RegisterFifoType) GetRxfifosize() RegisterFifoFieldRxfifosizeEnumType {
	return RegisterFifoFieldRxfifosizeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterFifoFieldRxfifosizeMask) >> RegisterFifoFieldRxfifosizeShift)
}

type RegisterFifoFieldRxfeEnumType bool

const (
	// RegisterFifoFieldRxfeEnumRxfe_0 Receive FIFO is not enabled. Buffer is depth 1.
	RegisterFifoFieldRxfeEnumRxfe_0 RegisterFifoFieldRxfeEnumType = false

	// RegisterFifoFieldRxfeEnumRxfe_1 Receive FIFO is enabled. Buffer is depth indicted by RXFIFOSIZE.
	RegisterFifoFieldRxfeEnumRxfe_1 RegisterFifoFieldRxfeEnumType = true

	RegisterFifoFieldRxfeShift = 3
	RegisterFifoFieldRxfeMask  = 0x8
)

// GetRxfe Receive FIFO Enable
func (r *RegisterFifoType) GetRxfe() RegisterFifoFieldRxfeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFifoFieldRxfeMask) != 0
}

// SetRxfe Receive FIFO Enable
func (r *RegisterFifoType) SetRxfe(value RegisterFifoFieldRxfeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdf80)|RegisterFifoFieldRxfeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdf80)&^RegisterFifoFieldRxfeMask)
	}
}

type RegisterFifoFieldTxfifosizeEnumType uint8

const (
	// RegisterFifoFieldTxfifosizeEnumTxfifosize_0 Transmit FIFO/Buffer depth = 1 dataword.
	RegisterFifoFieldTxfifosizeEnumTxfifosize_0 RegisterFifoFieldTxfifosizeEnumType = 0x0

	// RegisterFifoFieldTxfifosizeEnumTxfifosize_1 Transmit FIFO/Buffer depth = 4 datawords.
	RegisterFifoFieldTxfifosizeEnumTxfifosize_1 RegisterFifoFieldTxfifosizeEnumType = 0x1

	// RegisterFifoFieldTxfifosizeEnumTxfifosize_2 Transmit FIFO/Buffer depth = 8 datawords.
	RegisterFifoFieldTxfifosizeEnumTxfifosize_2 RegisterFifoFieldTxfifosizeEnumType = 0x2

	// RegisterFifoFieldTxfifosizeEnumTxfifosize_3 Transmit FIFO/Buffer depth = 16 datawords.
	RegisterFifoFieldTxfifosizeEnumTxfifosize_3 RegisterFifoFieldTxfifosizeEnumType = 0x3

	// RegisterFifoFieldTxfifosizeEnumTxfifosize_4 Transmit FIFO/Buffer depth = 32 datawords.
	RegisterFifoFieldTxfifosizeEnumTxfifosize_4 RegisterFifoFieldTxfifosizeEnumType = 0x4

	// RegisterFifoFieldTxfifosizeEnumTxfifosize_5 Transmit FIFO/Buffer depth = 64 datawords.
	RegisterFifoFieldTxfifosizeEnumTxfifosize_5 RegisterFifoFieldTxfifosizeEnumType = 0x5

	// RegisterFifoFieldTxfifosizeEnumTxfifosize_6 Transmit FIFO/Buffer depth = 128 datawords.
	RegisterFifoFieldTxfifosizeEnumTxfifosize_6 RegisterFifoFieldTxfifosizeEnumType = 0x6

	// RegisterFifoFieldTxfifosizeEnumTxfifosize_7 Transmit FIFO/Buffer depth = 256 datawords
	RegisterFifoFieldTxfifosizeEnumTxfifosize_7 RegisterFifoFieldTxfifosizeEnumType = 0x7

	RegisterFifoFieldTxfifosizeShift = 4
	RegisterFifoFieldTxfifosizeMask  = 0x70
)

// GetTxfifosize Transmit FIFO Buffer Depth
func (r *RegisterFifoType) GetTxfifosize() RegisterFifoFieldTxfifosizeEnumType {
	return RegisterFifoFieldTxfifosizeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterFifoFieldTxfifosizeMask) >> RegisterFifoFieldTxfifosizeShift)
}

type RegisterFifoFieldTxfeEnumType bool

const (
	// RegisterFifoFieldTxfeEnumTxfe_0 Transmit FIFO is not enabled. Buffer is depth 1.
	RegisterFifoFieldTxfeEnumTxfe_0 RegisterFifoFieldTxfeEnumType = false

	// RegisterFifoFieldTxfeEnumTxfe_1 Transmit FIFO is enabled. Buffer is depth indicated by TXFIFOSIZE.
	RegisterFifoFieldTxfeEnumTxfe_1 RegisterFifoFieldTxfeEnumType = true

	RegisterFifoFieldTxfeShift = 7
	RegisterFifoFieldTxfeMask  = 0x80
)

// GetTxfe Transmit FIFO Enable
func (r *RegisterFifoType) GetTxfe() RegisterFifoFieldTxfeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFifoFieldTxfeMask) != 0
}

// SetTxfe Transmit FIFO Enable
func (r *RegisterFifoType) SetTxfe(value RegisterFifoFieldTxfeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdf08)|RegisterFifoFieldTxfeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdf08)&^RegisterFifoFieldTxfeMask)
	}
}

type RegisterFifoFieldRxufeEnumType bool

const (
	// RegisterFifoFieldRxufeEnumRxufe_0 RXUF flag does not generate an interrupt to the host.
	RegisterFifoFieldRxufeEnumRxufe_0 RegisterFifoFieldRxufeEnumType = false

	// RegisterFifoFieldRxufeEnumRxufe_1 RXUF flag generates an interrupt to the host.
	RegisterFifoFieldRxufeEnumRxufe_1 RegisterFifoFieldRxufeEnumType = true

	RegisterFifoFieldRxufeShift = 8
	RegisterFifoFieldRxufeMask  = 0x100
)

// GetRxufe Receive FIFO Underflow Interrupt Enable
func (r *RegisterFifoType) GetRxufe() RegisterFifoFieldRxufeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFifoFieldRxufeMask) != 0
}

// SetRxufe Receive FIFO Underflow Interrupt Enable
func (r *RegisterFifoType) SetRxufe(value RegisterFifoFieldRxufeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xde88)|RegisterFifoFieldRxufeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xde88)&^RegisterFifoFieldRxufeMask)
	}
}

type RegisterFifoFieldTxofeEnumType bool

const (
	// RegisterFifoFieldTxofeEnumTxofe_0 TXOF flag does not generate an interrupt to the host.
	RegisterFifoFieldTxofeEnumTxofe_0 RegisterFifoFieldTxofeEnumType = false

	// RegisterFifoFieldTxofeEnumTxofe_1 TXOF flag generates an interrupt to the host.
	RegisterFifoFieldTxofeEnumTxofe_1 RegisterFifoFieldTxofeEnumType = true

	RegisterFifoFieldTxofeShift = 9
	RegisterFifoFieldTxofeMask  = 0x200
)

// GetTxofe Transmit FIFO Overflow Interrupt Enable
func (r *RegisterFifoType) GetTxofe() RegisterFifoFieldTxofeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFifoFieldTxofeMask) != 0
}

// SetTxofe Transmit FIFO Overflow Interrupt Enable
func (r *RegisterFifoType) SetTxofe(value RegisterFifoFieldTxofeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdd88)|RegisterFifoFieldTxofeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdd88)&^RegisterFifoFieldTxofeMask)
	}
}

type RegisterFifoFieldRxidenEnumType uint8

const (
	// RegisterFifoFieldRxidenEnumRxiden_0 Disable RDRF assertion due to partially filled FIFO when receiver is idle.
	RegisterFifoFieldRxidenEnumRxiden_0 RegisterFifoFieldRxidenEnumType = 0x0

	// RegisterFifoFieldRxidenEnumRxiden_1 Enable RDRF assertion due to partially filled FIFO when receiver is idle for 1 character.
	RegisterFifoFieldRxidenEnumRxiden_1 RegisterFifoFieldRxidenEnumType = 0x1

	// RegisterFifoFieldRxidenEnumRxiden_2 Enable RDRF assertion due to partially filled FIFO when receiver is idle for 2 characters.
	RegisterFifoFieldRxidenEnumRxiden_2 RegisterFifoFieldRxidenEnumType = 0x2

	// RegisterFifoFieldRxidenEnumRxiden_3 Enable RDRF assertion due to partially filled FIFO when receiver is idle for 4 characters.
	RegisterFifoFieldRxidenEnumRxiden_3 RegisterFifoFieldRxidenEnumType = 0x3

	// RegisterFifoFieldRxidenEnumRxiden_4 Enable RDRF assertion due to partially filled FIFO when receiver is idle for 8 characters.
	RegisterFifoFieldRxidenEnumRxiden_4 RegisterFifoFieldRxidenEnumType = 0x4

	// RegisterFifoFieldRxidenEnumRxiden_5 Enable RDRF assertion due to partially filled FIFO when receiver is idle for 16 characters.
	RegisterFifoFieldRxidenEnumRxiden_5 RegisterFifoFieldRxidenEnumType = 0x5

	// RegisterFifoFieldRxidenEnumRxiden_6 Enable RDRF assertion due to partially filled FIFO when receiver is idle for 32 characters.
	RegisterFifoFieldRxidenEnumRxiden_6 RegisterFifoFieldRxidenEnumType = 0x6

	// RegisterFifoFieldRxidenEnumRxiden_7 Enable RDRF assertion due to partially filled FIFO when receiver is idle for 64 characters.
	RegisterFifoFieldRxidenEnumRxiden_7 RegisterFifoFieldRxidenEnumType = 0x7

	RegisterFifoFieldRxidenShift = 10
	RegisterFifoFieldRxidenMask  = 0x1c00
)

// GetRxiden Receiver Idle Empty Enable
func (r *RegisterFifoType) GetRxiden() RegisterFifoFieldRxidenEnumType {
	return RegisterFifoFieldRxidenEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterFifoFieldRxidenMask) >> RegisterFifoFieldRxidenShift)
}

// SetRxiden Receiver Idle Empty Enable
func (r *RegisterFifoType) SetRxiden(value RegisterFifoFieldRxidenEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xc388)|(uint32(value)<<RegisterFifoFieldRxidenShift))
}

type RegisterFifoFieldRxflushEnumType bool

const (
	// RegisterFifoFieldRxflushEnumRxflush_0 No flush operation occurs.
	RegisterFifoFieldRxflushEnumRxflush_0 RegisterFifoFieldRxflushEnumType = false

	// RegisterFifoFieldRxflushEnumRxflush_1 All data in the receive FIFO/buffer is cleared out.
	RegisterFifoFieldRxflushEnumRxflush_1 RegisterFifoFieldRxflushEnumType = true

	RegisterFifoFieldRxflushShift = 14
	RegisterFifoFieldRxflushMask  = 0x4000
)

// GetRxflush Receive FIFO/Buffer Flush
func (r *RegisterFifoType) GetRxflush() RegisterFifoFieldRxflushEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFifoFieldRxflushMask) != 0
}

// SetRxflush Receive FIFO/Buffer Flush
func (r *RegisterFifoType) SetRxflush(value RegisterFifoFieldRxflushEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x9f88)|RegisterFifoFieldRxflushMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x9f88)&^RegisterFifoFieldRxflushMask)
	}
}

type RegisterFifoFieldTxflushEnumType bool

const (
	// RegisterFifoFieldTxflushEnumTxflush_0 No flush operation occurs.
	RegisterFifoFieldTxflushEnumTxflush_0 RegisterFifoFieldTxflushEnumType = false

	// RegisterFifoFieldTxflushEnumTxflush_1 All data in the transmit FIFO/Buffer is cleared out.
	RegisterFifoFieldTxflushEnumTxflush_1 RegisterFifoFieldTxflushEnumType = true

	RegisterFifoFieldTxflushShift = 15
	RegisterFifoFieldTxflushMask  = 0x8000
)

// GetTxflush Transmit FIFO/Buffer Flush
func (r *RegisterFifoType) GetTxflush() RegisterFifoFieldTxflushEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFifoFieldTxflushMask) != 0
}

// SetTxflush Transmit FIFO/Buffer Flush
func (r *RegisterFifoType) SetTxflush(value RegisterFifoFieldTxflushEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x5f88)|RegisterFifoFieldTxflushMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x5f88)&^RegisterFifoFieldTxflushMask)
	}
}

type RegisterFifoFieldRxufEnumType bool

const (
	// RegisterFifoFieldRxufEnumRxuf_0 No receive buffer underflow has occurred since the last time the flag was cleared.
	RegisterFifoFieldRxufEnumRxuf_0 RegisterFifoFieldRxufEnumType = false

	// RegisterFifoFieldRxufEnumRxuf_1 At least one receive buffer underflow has occurred since the last time the flag was cleared.
	RegisterFifoFieldRxufEnumRxuf_1 RegisterFifoFieldRxufEnumType = true

	RegisterFifoFieldRxufShift = 16
	RegisterFifoFieldRxufMask  = 0x10000
)

// GetRxuf Receiver Buffer Underflow Flag
func (r *RegisterFifoType) GetRxuf() RegisterFifoFieldRxufEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFifoFieldRxufMask) != 0
}

// ClearRxuf Receiver Buffer Underflow Flag
//
// ClearRxuf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterFifoType) ClearRxuf() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdf88)|RegisterFifoFieldRxufMask)
}

type RegisterFifoFieldTxofEnumType bool

const (
	// RegisterFifoFieldTxofEnumTxof_0 No transmit buffer overflow has occurred since the last time the flag was cleared.
	RegisterFifoFieldTxofEnumTxof_0 RegisterFifoFieldTxofEnumType = false

	// RegisterFifoFieldTxofEnumTxof_1 At least one transmit buffer overflow has occurred since the last time the flag was cleared.
	RegisterFifoFieldTxofEnumTxof_1 RegisterFifoFieldTxofEnumType = true

	RegisterFifoFieldTxofShift = 17
	RegisterFifoFieldTxofMask  = 0x20000
)

// GetTxof Transmitter Buffer Overflow Flag
func (r *RegisterFifoType) GetTxof() RegisterFifoFieldTxofEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFifoFieldTxofMask) != 0
}

// ClearTxof Transmitter Buffer Overflow Flag
//
// ClearTxof clears the field, leaving the other action fields of the register as they are.
func (r *RegisterFifoType) ClearTxof() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdf88)|RegisterFifoFieldTxofMask)
}

type RegisterFifoFieldRxemptEnumType bool

const (
	// RegisterFifoFieldRxemptEnumRxempt_0 Receive buffer is not empty.
	RegisterFifoFieldRxemptEnumRxempt_0 RegisterFifoFieldRxemptEnumType = false

	// RegisterFifoFieldRxemptEnumRxempt_1 Receive buffer is empty.
	RegisterFifoFieldRxemptEnumRxempt_1 RegisterFifoFieldRxemptEnumType = true

	RegisterFifoFieldRxemptShift = 22
	RegisterFifoFieldRxemptMask  = 0x400000
)

// GetRxempt Receive Buffer/FIFO Empty
func (r *RegisterFifoType) GetRxempt() RegisterFifoFieldRxemptEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFifoFieldRxemptMask) != 0
}

type RegisterFifoFieldTxemptEnumType bool

const (
	// RegisterFifoFieldTxemptEnumTxempt_0 Transmit buffer is not empty.
	RegisterFifoFieldTxemptEnumTxempt_0 RegisterFifoFieldTxemptEnumType = false

	// RegisterFifoFieldTxemptEnumTxempt_1 Transmit buffer is empty.
	RegisterFifoFieldTxemptEnumTxempt_1 RegisterFifoFieldTxemptEnumType = true

	RegisterFifoFieldTxemptShift = 23
	RegisterFifoFieldTxemptMask  = 0x800000
)

// GetTxempt Transmit Buffer/FIFO Empty
func (r *RegisterFifoType) GetTxempt() RegisterFifoFieldTxemptEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFifoFieldTxemptMask) != 0
}

// RegisterWaterType LPUART Watermark Register
type RegisterWaterType uint32

func (r *RegisterWaterType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWaterType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWaterType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWaterType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWaterType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWaterFieldTxwaterShift = 0
	RegisterWaterFieldTxwaterMask  = 0x3
)

// GetTxwater Transmit Watermark
func (r *RegisterWaterType) GetTxwater() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWaterFieldTxwaterMask) >> RegisterWaterFieldTxwaterShift)
}

// SetTxwater Transmit Watermark
func (r *RegisterWaterType) SetTxwater(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWaterFieldTxwaterMask)|(uint32(value)<<RegisterWaterFieldTxwaterShift))
}

const (
	RegisterWaterFieldTxcountShift = 8
	RegisterWaterFieldTxcountMask  = 0x700
)

// GetTxcount Transmit Counter
func (r *RegisterWaterType) GetTxcount() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWaterFieldTxcountMask) >> RegisterWaterFieldTxcountShift)
}

const (
	RegisterWaterFieldRxwaterShift = 16
	RegisterWaterFieldRxwaterMask  = 0x30000
)

// GetRxwater Receive Watermark
func (r *RegisterWaterType) GetRxwater() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWaterFieldRxwaterMask) >> RegisterWaterFieldRxwaterShift)
}

// SetRxwater Receive Watermark
func (r *RegisterWaterType) SetRxwater(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWaterFieldRxwaterMask)|(uint32(value)<<RegisterWaterFieldRxwaterShift))
}

const (
	RegisterWaterFieldRxcountShift = 24
	RegisterWaterFieldRxcountMask  = 0x7000000
)

// GetRxcount Receive Counter
func (r *RegisterWaterType) GetRxcount() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWaterFieldRxcountMask) >> RegisterWaterFieldRxcountShift)
}
