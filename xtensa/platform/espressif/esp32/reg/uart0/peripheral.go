//go:build xtensa && lx6 && atomics && (esp32 || esp32qemu)

package uart0

import (
	"unsafe"
	"volatile"
)

var (
	Uart0 = (*_uart0)(unsafe.Pointer(uintptr(0x3ff40000)))
	Uart1 = (*_uart0)(unsafe.Pointer(uintptr(0x3ff50000)))
	Uart2 = (*_uart0)(unsafe.Pointer(uintptr(0x3ff6e000)))

	Instances = [3]*_uart0{
		Uart0,
		Uart1,
		Uart2,
	}
)

type _uart0 struct {
	Fifo         RegisterFifoType
	Intraw       RegisterIntrawType
	Intst        RegisterIntstType
	Intena       RegisterIntenaType
	Intclr       RegisterIntclrType
	Clkdiv       RegisterClkdivType
	Autobaud     RegisterAutobaudType
	Status       RegisterStatusType
	Conf0        RegisterConf0Type
	Conf1        RegisterConf1Type
	Lowpulse     RegisterLowpulseType
	Highpulse    RegisterHighpulseType
	Rxdcnt       RegisterRxdcntType
	Flowconf     RegisterFlowconfType
	Sleepconf    RegisterSleepconfType
	Swfcconf     RegisterSwfcconfType
	Idleconf     RegisterIdleconfType
	Rs485conf    RegisterRs485confType
	Atcmdprecnt  RegisterAtcmdprecntType
	Atcmdpostcnt RegisterAtcmdpostcntType
	Atcmdgaptout RegisterAtcmdgaptoutType
	Atcmdchar    RegisterAtcmdcharType
	Memconf      RegisterMemconfType
	Memtxstatus  RegisterMemtxstatusType
	Memrxstatus  RegisterMemrxstatusType
	Memcntstatus RegisterMemcntstatusType
	Pospulse     RegisterPospulseType
	Negpulse     RegisterNegpulseType
	_            [8]byte
	Date         RegisterDateType
	Id           RegisterIdType
}

type RegisterFifoType uint32

func (r *RegisterFifoType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFifoType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFifoType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFifoType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFifoType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFifoFieldRxfifordbyteShift = 0
	RegisterFifoFieldRxfifordbyteMask  = 0xff
)

// GetRxfifordbyte This register stores one byte data read by rx fifo.
func (r *RegisterFifoType) GetRxfifordbyte() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFifoFieldRxfifordbyteMask) >> RegisterFifoFieldRxfifordbyteShift)
}

// SetRxfifordbyte This register stores one byte data read by rx fifo.
func (r *RegisterFifoType) SetRxfifordbyte(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFifoFieldRxfifordbyteMask)|(uint32(value)<<RegisterFifoFieldRxfifordbyteShift))
}

type RegisterIntrawType uint32

func (r *RegisterIntrawType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntrawType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntrawType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntrawType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntrawType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntrawFieldRxfifofullintrawShift = 0
	RegisterIntrawFieldRxfifofullintrawMask  = 0x1
)

// GetRxfifofullintraw This interrupt raw bit turns to high level when receiver receives more data than (rx_flow_thrhd_h3 rx_flow_thrhd).
func (r *RegisterIntrawType) GetRxfifofullintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldRxfifofullintrawMask) != 0
}

const (
	RegisterIntrawFieldTxfifoemptyintrawShift = 1
	RegisterIntrawFieldTxfifoemptyintrawMask  = 0x2
)

// GetTxfifoemptyintraw This interrupt raw bit turns to high level when the amount of data in transmitter's fifo is less than ((tx_mem_cnttxfifo_cnt) .
func (r *RegisterIntrawType) GetTxfifoemptyintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTxfifoemptyintrawMask) != 0
}

const (
	RegisterIntrawFieldParityerrintrawShift = 2
	RegisterIntrawFieldParityerrintrawMask  = 0x4
)

// GetParityerrintraw This interrupt raw bit turns to high level when receiver detects the parity error of data.
func (r *RegisterIntrawType) GetParityerrintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldParityerrintrawMask) != 0
}

const (
	RegisterIntrawFieldFrmerrintrawShift = 3
	RegisterIntrawFieldFrmerrintrawMask  = 0x8
)

// GetFrmerrintraw This interrupt raw bit turns to high level when receiver detects data's frame error .
func (r *RegisterIntrawType) GetFrmerrintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldFrmerrintrawMask) != 0
}

const (
	RegisterIntrawFieldRxfifoovfintrawShift = 4
	RegisterIntrawFieldRxfifoovfintrawMask  = 0x10
)

// GetRxfifoovfintraw This interrupt raw bit turns to high level when receiver receives more data than the fifo can store.
func (r *RegisterIntrawType) GetRxfifoovfintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldRxfifoovfintrawMask) != 0
}

const (
	RegisterIntrawFieldDsrchgintrawShift = 5
	RegisterIntrawFieldDsrchgintrawMask  = 0x20
)

// GetDsrchgintraw This interrupt raw bit turns to high level when receiver detects the edge change of dsrn signal.
func (r *RegisterIntrawType) GetDsrchgintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldDsrchgintrawMask) != 0
}

const (
	RegisterIntrawFieldCtschgintrawShift = 6
	RegisterIntrawFieldCtschgintrawMask  = 0x40
)

// GetCtschgintraw This interrupt raw bit turns to high level when receiver detects the edge change of ctsn signal.
func (r *RegisterIntrawType) GetCtschgintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldCtschgintrawMask) != 0
}

const (
	RegisterIntrawFieldBrkdetintrawShift = 7
	RegisterIntrawFieldBrkdetintrawMask  = 0x80
)

// GetBrkdetintraw This interrupt raw bit turns to high level when receiver detects the 0 after the stop bit.
func (r *RegisterIntrawType) GetBrkdetintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldBrkdetintrawMask) != 0
}

const (
	RegisterIntrawFieldRxfifotoutintrawShift = 8
	RegisterIntrawFieldRxfifotoutintrawMask  = 0x100
)

// GetRxfifotoutintraw This interrupt raw bit turns to high level when receiver takes more time than rx_tout_thrhd to receive a byte.
func (r *RegisterIntrawType) GetRxfifotoutintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldRxfifotoutintrawMask) != 0
}

const (
	RegisterIntrawFieldSwxonintrawShift = 9
	RegisterIntrawFieldSwxonintrawMask  = 0x200
)

// GetSwxonintraw This interrupt raw bit turns to high level when receiver receives xoff char with uart_sw_flow_con_en is set to 1.
func (r *RegisterIntrawType) GetSwxonintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldSwxonintrawMask) != 0
}

const (
	RegisterIntrawFieldSwxoffintrawShift = 10
	RegisterIntrawFieldSwxoffintrawMask  = 0x400
)

// GetSwxoffintraw This interrupt raw bit turns to high level when receiver receives xon char with uart_sw_flow_con_en is set to 1.
func (r *RegisterIntrawType) GetSwxoffintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldSwxoffintrawMask) != 0
}

const (
	RegisterIntrawFieldGlitchdetintrawShift = 11
	RegisterIntrawFieldGlitchdetintrawMask  = 0x800
)

// GetGlitchdetintraw This interrupt raw bit turns to high level when receiver detects the start bit.
func (r *RegisterIntrawType) GetGlitchdetintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldGlitchdetintrawMask) != 0
}

const (
	RegisterIntrawFieldTxbrkdoneintrawShift = 12
	RegisterIntrawFieldTxbrkdoneintrawMask  = 0x1000
)

// GetTxbrkdoneintraw This interrupt raw bit turns to high level when transmitter completes sendding 0 after all the datas in transmitter's fifo are send.
func (r *RegisterIntrawType) GetTxbrkdoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTxbrkdoneintrawMask) != 0
}

const (
	RegisterIntrawFieldTxbrkidledoneintrawShift = 13
	RegisterIntrawFieldTxbrkidledoneintrawMask  = 0x2000
)

// GetTxbrkidledoneintraw This interrupt raw bit turns to high level when transmitter has kept the shortest duration after the last data has been send.
func (r *RegisterIntrawType) GetTxbrkidledoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTxbrkidledoneintrawMask) != 0
}

const (
	RegisterIntrawFieldTxdoneintrawShift = 14
	RegisterIntrawFieldTxdoneintrawMask  = 0x4000
)

// GetTxdoneintraw This interrupt raw bit turns to high level when transmitter has send all the data in fifo.
func (r *RegisterIntrawType) GetTxdoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTxdoneintrawMask) != 0
}

const (
	RegisterIntrawFieldRs485parityerrintrawShift = 15
	RegisterIntrawFieldRs485parityerrintrawMask  = 0x8000
)

// GetRs485parityerrintraw This interrupt raw bit turns to high level when rs485 detects the parity error.
func (r *RegisterIntrawType) GetRs485parityerrintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldRs485parityerrintrawMask) != 0
}

const (
	RegisterIntrawFieldRs485frmerrintrawShift = 16
	RegisterIntrawFieldRs485frmerrintrawMask  = 0x10000
)

// GetRs485frmerrintraw This interrupt raw bit turns to high level when rs485 detects the data frame error.
func (r *RegisterIntrawType) GetRs485frmerrintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldRs485frmerrintrawMask) != 0
}

const (
	RegisterIntrawFieldRs485clashintrawShift = 17
	RegisterIntrawFieldRs485clashintrawMask  = 0x20000
)

// GetRs485clashintraw This interrupt raw bit turns to high level when rs485 detects the clash between transmitter and receiver.
func (r *RegisterIntrawType) GetRs485clashintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldRs485clashintrawMask) != 0
}

const (
	RegisterIntrawFieldAtcmdchardetintrawShift = 18
	RegisterIntrawFieldAtcmdchardetintrawMask  = 0x40000
)

// GetAtcmdchardetintraw This interrupt raw bit turns to high level when receiver detects the configured at_cmd chars.
func (r *RegisterIntrawType) GetAtcmdchardetintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldAtcmdchardetintrawMask) != 0
}

type RegisterIntstType uint32

func (r *RegisterIntstType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntstType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntstType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntstType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntstType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntstFieldRxfifofullintstShift = 0
	RegisterIntstFieldRxfifofullintstMask  = 0x1
)

// GetRxfifofullintst This is the status bit for rxfifo_full_int_raw when rxfifo_full_int_ena is set to 1.
func (r *RegisterIntstType) GetRxfifofullintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldRxfifofullintstMask) != 0
}

const (
	RegisterIntstFieldTxfifoemptyintstShift = 1
	RegisterIntstFieldTxfifoemptyintstMask  = 0x2
)

// GetTxfifoemptyintst This is the status bit for txfifo_empty_int_raw when txfifo_empty_int_ena is set to 1.
func (r *RegisterIntstType) GetTxfifoemptyintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTxfifoemptyintstMask) != 0
}

const (
	RegisterIntstFieldParityerrintstShift = 2
	RegisterIntstFieldParityerrintstMask  = 0x4
)

// GetParityerrintst This is the status bit for parity_err_int_raw when parity_err_int_ena is set to 1.
func (r *RegisterIntstType) GetParityerrintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldParityerrintstMask) != 0
}

const (
	RegisterIntstFieldFrmerrintstShift = 3
	RegisterIntstFieldFrmerrintstMask  = 0x8
)

// GetFrmerrintst This is the status bit for frm_err_int_raw when fm_err_int_ena is set to 1.
func (r *RegisterIntstType) GetFrmerrintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldFrmerrintstMask) != 0
}

const (
	RegisterIntstFieldRxfifoovfintstShift = 4
	RegisterIntstFieldRxfifoovfintstMask  = 0x10
)

// GetRxfifoovfintst This is the status bit for rxfifo_ovf_int_raw when rxfifo_ovf_int_ena is set to 1.
func (r *RegisterIntstType) GetRxfifoovfintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldRxfifoovfintstMask) != 0
}

const (
	RegisterIntstFieldDsrchgintstShift = 5
	RegisterIntstFieldDsrchgintstMask  = 0x20
)

// GetDsrchgintst This is the status bit for dsr_chg_int_raw when dsr_chg_int_ena is set to 1.
func (r *RegisterIntstType) GetDsrchgintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldDsrchgintstMask) != 0
}

const (
	RegisterIntstFieldCtschgintstShift = 6
	RegisterIntstFieldCtschgintstMask  = 0x40
)

// GetCtschgintst This is the status bit for cts_chg_int_raw when cts_chg_int_ena is set to 1.
func (r *RegisterIntstType) GetCtschgintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldCtschgintstMask) != 0
}

const (
	RegisterIntstFieldBrkdetintstShift = 7
	RegisterIntstFieldBrkdetintstMask  = 0x80
)

// GetBrkdetintst This is the status bit for brk_det_int_raw when brk_det_int_ena is set to 1.
func (r *RegisterIntstType) GetBrkdetintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldBrkdetintstMask) != 0
}

const (
	RegisterIntstFieldRxfifotoutintstShift = 8
	RegisterIntstFieldRxfifotoutintstMask  = 0x100
)

// GetRxfifotoutintst This is the status bit for rxfifo_tout_int_raw when rxfifo_tout_int_ena is set to 1.
func (r *RegisterIntstType) GetRxfifotoutintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldRxfifotoutintstMask) != 0
}

const (
	RegisterIntstFieldSwxonintstShift = 9
	RegisterIntstFieldSwxonintstMask  = 0x200
)

// GetSwxonintst This is the status bit for sw_xon_int_raw when sw_xon_int_ena is set to 1.
func (r *RegisterIntstType) GetSwxonintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldSwxonintstMask) != 0
}

const (
	RegisterIntstFieldSwxoffintstShift = 10
	RegisterIntstFieldSwxoffintstMask  = 0x400
)

// GetSwxoffintst This is the status bit for sw_xoff_int_raw when sw_xoff_int_ena is set to 1.
func (r *RegisterIntstType) GetSwxoffintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldSwxoffintstMask) != 0
}

const (
	RegisterIntstFieldGlitchdetintstShift = 11
	RegisterIntstFieldGlitchdetintstMask  = 0x800
)

// GetGlitchdetintst This is the status bit for glitch_det_int_raw when glitch_det_int_ena is set to 1.
func (r *RegisterIntstType) GetGlitchdetintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldGlitchdetintstMask) != 0
}

const (
	RegisterIntstFieldTxbrkdoneintstShift = 12
	RegisterIntstFieldTxbrkdoneintstMask  = 0x1000
)

// GetTxbrkdoneintst This is the status bit for tx_brk_done_int_raw when tx_brk_done_int_ena is set to 1.
func (r *RegisterIntstType) GetTxbrkdoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTxbrkdoneintstMask) != 0
}

const (
	RegisterIntstFieldTxbrkidledoneintstShift = 13
	RegisterIntstFieldTxbrkidledoneintstMask  = 0x2000
)

// GetTxbrkidledoneintst This is the stauts bit for tx_brk_idle_done_int_raw when tx_brk_idle_done_int_ena is set to 1.
func (r *RegisterIntstType) GetTxbrkidledoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTxbrkidledoneintstMask) != 0
}

const (
	RegisterIntstFieldTxdoneintstShift = 14
	RegisterIntstFieldTxdoneintstMask  = 0x4000
)

// GetTxdoneintst This is the status bit for tx_done_int_raw when tx_done_int_ena is set to 1.
func (r *RegisterIntstType) GetTxdoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTxdoneintstMask) != 0
}

const (
	RegisterIntstFieldRs485parityerrintstShift = 15
	RegisterIntstFieldRs485parityerrintstMask  = 0x8000
)

// GetRs485parityerrintst This is the status bit for rs485_parity_err_int_raw when rs485_parity_int_ena is set to 1.
func (r *RegisterIntstType) GetRs485parityerrintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldRs485parityerrintstMask) != 0
}

const (
	RegisterIntstFieldRs485frmerrintstShift = 16
	RegisterIntstFieldRs485frmerrintstMask  = 0x10000
)

// GetRs485frmerrintst This is the status bit for rs485_fm_err_int_raw when rs485_fm_err_int_ena is set to 1.
func (r *RegisterIntstType) GetRs485frmerrintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldRs485frmerrintstMask) != 0
}

const (
	RegisterIntstFieldRs485clashintstShift = 17
	RegisterIntstFieldRs485clashintstMask  = 0x20000
)

// GetRs485clashintst This is the status bit for rs485_clash_int_raw when rs485_clash_int_ena is set to 1.
func (r *RegisterIntstType) GetRs485clashintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldRs485clashintstMask) != 0
}

const (
	RegisterIntstFieldAtcmdchardetintstShift = 18
	RegisterIntstFieldAtcmdchardetintstMask  = 0x40000
)

// GetAtcmdchardetintst This is the status bit for at_cmd_det_int_raw when at_cmd_char_det_int_ena is set to 1.
func (r *RegisterIntstType) GetAtcmdchardetintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldAtcmdchardetintstMask) != 0
}

type RegisterIntenaType uint32

func (r *RegisterIntenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntenaFieldRxfifofullintenaShift = 0
	RegisterIntenaFieldRxfifofullintenaMask  = 0x1
)

// GetRxfifofullintena This is the enable bit for rxfifo_full_int_st register.
func (r *RegisterIntenaType) GetRxfifofullintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldRxfifofullintenaMask) != 0
}

// SetRxfifofullintena This is the enable bit for rxfifo_full_int_st register.
func (r *RegisterIntenaType) SetRxfifofullintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldRxfifofullintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldRxfifofullintenaMask)
	}
}

const (
	RegisterIntenaFieldTxfifoemptyintenaShift = 1
	RegisterIntenaFieldTxfifoemptyintenaMask  = 0x2
)

// GetTxfifoemptyintena This is the enable bit for rxfifo_full_int_st register.
func (r *RegisterIntenaType) GetTxfifoemptyintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTxfifoemptyintenaMask) != 0
}

// SetTxfifoemptyintena This is the enable bit for rxfifo_full_int_st register.
func (r *RegisterIntenaType) SetTxfifoemptyintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTxfifoemptyintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTxfifoemptyintenaMask)
	}
}

const (
	RegisterIntenaFieldParityerrintenaShift = 2
	RegisterIntenaFieldParityerrintenaMask  = 0x4
)

// GetParityerrintena This is the enable bit for parity_err_int_st register.
func (r *RegisterIntenaType) GetParityerrintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldParityerrintenaMask) != 0
}

// SetParityerrintena This is the enable bit for parity_err_int_st register.
func (r *RegisterIntenaType) SetParityerrintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldParityerrintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldParityerrintenaMask)
	}
}

const (
	RegisterIntenaFieldFrmerrintenaShift = 3
	RegisterIntenaFieldFrmerrintenaMask  = 0x8
)

// GetFrmerrintena This is the enable bit for frm_err_int_st register.
func (r *RegisterIntenaType) GetFrmerrintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldFrmerrintenaMask) != 0
}

// SetFrmerrintena This is the enable bit for frm_err_int_st register.
func (r *RegisterIntenaType) SetFrmerrintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldFrmerrintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldFrmerrintenaMask)
	}
}

const (
	RegisterIntenaFieldRxfifoovfintenaShift = 4
	RegisterIntenaFieldRxfifoovfintenaMask  = 0x10
)

// GetRxfifoovfintena This is the enable bit for rxfifo_ovf_int_st register.
func (r *RegisterIntenaType) GetRxfifoovfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldRxfifoovfintenaMask) != 0
}

// SetRxfifoovfintena This is the enable bit for rxfifo_ovf_int_st register.
func (r *RegisterIntenaType) SetRxfifoovfintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldRxfifoovfintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldRxfifoovfintenaMask)
	}
}

const (
	RegisterIntenaFieldDsrchgintenaShift = 5
	RegisterIntenaFieldDsrchgintenaMask  = 0x20
)

// GetDsrchgintena This is the enable bit for dsr_chg_int_st register.
func (r *RegisterIntenaType) GetDsrchgintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldDsrchgintenaMask) != 0
}

// SetDsrchgintena This is the enable bit for dsr_chg_int_st register.
func (r *RegisterIntenaType) SetDsrchgintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldDsrchgintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldDsrchgintenaMask)
	}
}

const (
	RegisterIntenaFieldCtschgintenaShift = 6
	RegisterIntenaFieldCtschgintenaMask  = 0x40
)

// GetCtschgintena This is the enable bit for cts_chg_int_st register.
func (r *RegisterIntenaType) GetCtschgintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldCtschgintenaMask) != 0
}

// SetCtschgintena This is the enable bit for cts_chg_int_st register.
func (r *RegisterIntenaType) SetCtschgintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldCtschgintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldCtschgintenaMask)
	}
}

const (
	RegisterIntenaFieldBrkdetintenaShift = 7
	RegisterIntenaFieldBrkdetintenaMask  = 0x80
)

// GetBrkdetintena This is the enable bit for brk_det_int_st register.
func (r *RegisterIntenaType) GetBrkdetintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldBrkdetintenaMask) != 0
}

// SetBrkdetintena This is the enable bit for brk_det_int_st register.
func (r *RegisterIntenaType) SetBrkdetintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldBrkdetintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldBrkdetintenaMask)
	}
}

const (
	RegisterIntenaFieldRxfifotoutintenaShift = 8
	RegisterIntenaFieldRxfifotoutintenaMask  = 0x100
)

// GetRxfifotoutintena This is the enable bit for rxfifo_tout_int_st register.
func (r *RegisterIntenaType) GetRxfifotoutintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldRxfifotoutintenaMask) != 0
}

// SetRxfifotoutintena This is the enable bit for rxfifo_tout_int_st register.
func (r *RegisterIntenaType) SetRxfifotoutintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldRxfifotoutintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldRxfifotoutintenaMask)
	}
}

const (
	RegisterIntenaFieldSwxonintenaShift = 9
	RegisterIntenaFieldSwxonintenaMask  = 0x200
)

// GetSwxonintena This is the enable bit for sw_xon_int_st register.
func (r *RegisterIntenaType) GetSwxonintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldSwxonintenaMask) != 0
}

// SetSwxonintena This is the enable bit for sw_xon_int_st register.
func (r *RegisterIntenaType) SetSwxonintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldSwxonintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldSwxonintenaMask)
	}
}

const (
	RegisterIntenaFieldSwxoffintenaShift = 10
	RegisterIntenaFieldSwxoffintenaMask  = 0x400
)

// GetSwxoffintena This is the enable bit for sw_xoff_int_st register.
func (r *RegisterIntenaType) GetSwxoffintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldSwxoffintenaMask) != 0
}

// SetSwxoffintena This is the enable bit for sw_xoff_int_st register.
func (r *RegisterIntenaType) SetSwxoffintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldSwxoffintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldSwxoffintenaMask)
	}
}

const (
	RegisterIntenaFieldGlitchdetintenaShift = 11
	RegisterIntenaFieldGlitchdetintenaMask  = 0x800
)

// GetGlitchdetintena This is the enable bit for glitch_det_int_st register.
func (r *RegisterIntenaType) GetGlitchdetintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldGlitchdetintenaMask) != 0
}

// SetGlitchdetintena This is the enable bit for glitch_det_int_st register.
func (r *RegisterIntenaType) SetGlitchdetintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldGlitchdetintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldGlitchdetintenaMask)
	}
}

const (
	RegisterIntenaFieldTxbrkdoneintenaShift = 12
	RegisterIntenaFieldTxbrkdoneintenaMask  = 0x1000
)

// GetTxbrkdoneintena This is the enable bit for tx_brk_done_int_st register.
func (r *RegisterIntenaType) GetTxbrkdoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTxbrkdoneintenaMask) != 0
}

// SetTxbrkdoneintena This is the enable bit for tx_brk_done_int_st register.
func (r *RegisterIntenaType) SetTxbrkdoneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTxbrkdoneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTxbrkdoneintenaMask)
	}
}

const (
	RegisterIntenaFieldTxbrkidledoneintenaShift = 13
	RegisterIntenaFieldTxbrkidledoneintenaMask  = 0x2000
)

// GetTxbrkidledoneintena This is the enable bit for tx_brk_idle_done_int_st register.
func (r *RegisterIntenaType) GetTxbrkidledoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTxbrkidledoneintenaMask) != 0
}

// SetTxbrkidledoneintena This is the enable bit for tx_brk_idle_done_int_st register.
func (r *RegisterIntenaType) SetTxbrkidledoneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTxbrkidledoneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTxbrkidledoneintenaMask)
	}
}

const (
	RegisterIntenaFieldTxdoneintenaShift = 14
	RegisterIntenaFieldTxdoneintenaMask  = 0x4000
)

// GetTxdoneintena This is the enable bit for tx_done_int_st register.
func (r *RegisterIntenaType) GetTxdoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTxdoneintenaMask) != 0
}

// SetTxdoneintena This is the enable bit for tx_done_int_st register.
func (r *RegisterIntenaType) SetTxdoneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTxdoneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTxdoneintenaMask)
	}
}

const (
	RegisterIntenaFieldRs485parityerrintenaShift = 15
	RegisterIntenaFieldRs485parityerrintenaMask  = 0x8000
)

// GetRs485parityerrintena This is the enable bit for rs485_parity_err_int_st register.
func (r *RegisterIntenaType) GetRs485parityerrintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldRs485parityerrintenaMask) != 0
}

// SetRs485parityerrintena This is the enable bit for rs485_parity_err_int_st register.
func (r *RegisterIntenaType) SetRs485parityerrintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldRs485parityerrintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldRs485parityerrintenaMask)
	}
}

const (
	RegisterIntenaFieldRs485frmerrintenaShift = 16
	RegisterIntenaFieldRs485frmerrintenaMask  = 0x10000
)

// GetRs485frmerrintena This is the enable bit for rs485_parity_err_int_st register.
func (r *RegisterIntenaType) GetRs485frmerrintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldRs485frmerrintenaMask) != 0
}

// SetRs485frmerrintena This is the enable bit for rs485_parity_err_int_st register.
func (r *RegisterIntenaType) SetRs485frmerrintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldRs485frmerrintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldRs485frmerrintenaMask)
	}
}

const (
	RegisterIntenaFieldRs485clashintenaShift = 17
	RegisterIntenaFieldRs485clashintenaMask  = 0x20000
)

// GetRs485clashintena This is the enable bit for rs485_clash_int_st register.
func (r *RegisterIntenaType) GetRs485clashintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldRs485clashintenaMask) != 0
}

// SetRs485clashintena This is the enable bit for rs485_clash_int_st register.
func (r *RegisterIntenaType) SetRs485clashintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldRs485clashintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldRs485clashintenaMask)
	}
}

const (
	RegisterIntenaFieldAtcmdchardetintenaShift = 18
	RegisterIntenaFieldAtcmdchardetintenaMask  = 0x40000
)

// GetAtcmdchardetintena This is the enable bit for at_cmd_char_det_int_st register.
func (r *RegisterIntenaType) GetAtcmdchardetintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldAtcmdchardetintenaMask) != 0
}

// SetAtcmdchardetintena This is the enable bit for at_cmd_char_det_int_st register.
func (r *RegisterIntenaType) SetAtcmdchardetintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldAtcmdchardetintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldAtcmdchardetintenaMask)
	}
}

type RegisterIntclrType uint32

func (r *RegisterIntclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntclrFieldRxfifofullintclrShift = 0
	RegisterIntclrFieldRxfifofullintclrMask  = 0x1
)

// SetRxfifofullintclr Set this bit to clear the rxfifo_full_int_raw interrupt.
func (r *RegisterIntclrType) SetRxfifofullintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldRxfifofullintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldRxfifofullintclrMask)
	}
}

const (
	RegisterIntclrFieldTxfifoemptyintclrShift = 1
	RegisterIntclrFieldTxfifoemptyintclrMask  = 0x2
)

// SetTxfifoemptyintclr Set this bit to clear txfifo_empty_int_raw interrupt.
func (r *RegisterIntclrType) SetTxfifoemptyintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTxfifoemptyintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTxfifoemptyintclrMask)
	}
}

const (
	RegisterIntclrFieldParityerrintclrShift = 2
	RegisterIntclrFieldParityerrintclrMask  = 0x4
)

// SetParityerrintclr Set this bit to clear parity_err_int_raw interrupt.
func (r *RegisterIntclrType) SetParityerrintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldParityerrintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldParityerrintclrMask)
	}
}

const (
	RegisterIntclrFieldFrmerrintclrShift = 3
	RegisterIntclrFieldFrmerrintclrMask  = 0x8
)

// SetFrmerrintclr Set this bit to clear frm_err_int_raw interrupt.
func (r *RegisterIntclrType) SetFrmerrintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldFrmerrintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldFrmerrintclrMask)
	}
}

const (
	RegisterIntclrFieldRxfifoovfintclrShift = 4
	RegisterIntclrFieldRxfifoovfintclrMask  = 0x10
)

// SetRxfifoovfintclr Set this bit to clear rxfifo_ovf_int_raw interrupt.
func (r *RegisterIntclrType) SetRxfifoovfintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldRxfifoovfintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldRxfifoovfintclrMask)
	}
}

const (
	RegisterIntclrFieldDsrchgintclrShift = 5
	RegisterIntclrFieldDsrchgintclrMask  = 0x20
)

// SetDsrchgintclr Set this bit to clear the dsr_chg_int_raw interrupt.
func (r *RegisterIntclrType) SetDsrchgintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldDsrchgintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldDsrchgintclrMask)
	}
}

const (
	RegisterIntclrFieldCtschgintclrShift = 6
	RegisterIntclrFieldCtschgintclrMask  = 0x40
)

// SetCtschgintclr Set this bit to clear the cts_chg_int_raw interrupt.
func (r *RegisterIntclrType) SetCtschgintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldCtschgintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldCtschgintclrMask)
	}
}

const (
	RegisterIntclrFieldBrkdetintclrShift = 7
	RegisterIntclrFieldBrkdetintclrMask  = 0x80
)

// SetBrkdetintclr Set this bit to clear the brk_det_int_raw interrupt.
func (r *RegisterIntclrType) SetBrkdetintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldBrkdetintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldBrkdetintclrMask)
	}
}

const (
	RegisterIntclrFieldRxfifotoutintclrShift = 8
	RegisterIntclrFieldRxfifotoutintclrMask  = 0x100
)

// SetRxfifotoutintclr Set this bit to clear the rxfifo_tout_int_raw interrupt.
func (r *RegisterIntclrType) SetRxfifotoutintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldRxfifotoutintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldRxfifotoutintclrMask)
	}
}

const (
	RegisterIntclrFieldSwxonintclrShift = 9
	RegisterIntclrFieldSwxonintclrMask  = 0x200
)

// SetSwxonintclr Set this bit to clear the sw_xon_int_raw interrupt.
func (r *RegisterIntclrType) SetSwxonintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldSwxonintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldSwxonintclrMask)
	}
}

const (
	RegisterIntclrFieldSwxoffintclrShift = 10
	RegisterIntclrFieldSwxoffintclrMask  = 0x400
)

// SetSwxoffintclr Set this bit to clear the sw_xon_int_raw interrupt.
func (r *RegisterIntclrType) SetSwxoffintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldSwxoffintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldSwxoffintclrMask)
	}
}

const (
	RegisterIntclrFieldGlitchdetintclrShift = 11
	RegisterIntclrFieldGlitchdetintclrMask  = 0x800
)

// SetGlitchdetintclr Set this bit to clear the glitch_det_int_raw interrupt.
func (r *RegisterIntclrType) SetGlitchdetintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldGlitchdetintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldGlitchdetintclrMask)
	}
}

const (
	RegisterIntclrFieldTxbrkdoneintclrShift = 12
	RegisterIntclrFieldTxbrkdoneintclrMask  = 0x1000
)

// SetTxbrkdoneintclr Set this bit to clear the tx_brk_done_int_raw interrupt..
func (r *RegisterIntclrType) SetTxbrkdoneintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTxbrkdoneintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTxbrkdoneintclrMask)
	}
}

const (
	RegisterIntclrFieldTxbrkidledoneintclrShift = 13
	RegisterIntclrFieldTxbrkidledoneintclrMask  = 0x2000
)

// SetTxbrkidledoneintclr Set this bit to clear the tx_brk_idle_done_int_raw interrupt.
func (r *RegisterIntclrType) SetTxbrkidledoneintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTxbrkidledoneintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTxbrkidledoneintclrMask)
	}
}

const (
	RegisterIntclrFieldTxdoneintclrShift = 14
	RegisterIntclrFieldTxdoneintclrMask  = 0x4000
)

// SetTxdoneintclr Set this bit to clear the tx_done_int_raw interrupt.
func (r *RegisterIntclrType) SetTxdoneintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTxdoneintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTxdoneintclrMask)
	}
}

const (
	RegisterIntclrFieldRs485parityerrintclrShift = 15
	RegisterIntclrFieldRs485parityerrintclrMask  = 0x8000
)

// SetRs485parityerrintclr Set this bit to clear the rs485_parity_err_int_raw interrupt.
func (r *RegisterIntclrType) SetRs485parityerrintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldRs485parityerrintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldRs485parityerrintclrMask)
	}
}

const (
	RegisterIntclrFieldRs485frmerrintclrShift = 16
	RegisterIntclrFieldRs485frmerrintclrMask  = 0x10000
)

// SetRs485frmerrintclr Set this bit to clear the rs485_frm_err_int_raw interrupt.
func (r *RegisterIntclrType) SetRs485frmerrintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldRs485frmerrintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldRs485frmerrintclrMask)
	}
}

const (
	RegisterIntclrFieldRs485clashintclrShift = 17
	RegisterIntclrFieldRs485clashintclrMask  = 0x20000
)

// SetRs485clashintclr Set this bit to clear the rs485_clash_int_raw interrupt.
func (r *RegisterIntclrType) SetRs485clashintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldRs485clashintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldRs485clashintclrMask)
	}
}

const (
	RegisterIntclrFieldAtcmdchardetintclrShift = 18
	RegisterIntclrFieldAtcmdchardetintclrMask  = 0x40000
)

// SetAtcmdchardetintclr Set this bit to clear the at_cmd_char_det_int_raw interrupt.
func (r *RegisterIntclrType) SetAtcmdchardetintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldAtcmdchardetintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldAtcmdchardetintclrMask)
	}
}

type RegisterClkdivType uint32

func (r *RegisterClkdivType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkdivType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkdivType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkdivType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkdivType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClkdivFieldClkdivShift = 0
	RegisterClkdivFieldClkdivMask  = 0xfffff
)

// GetClkdiv The register value is the integer part of the frequency divider's factor.
func (r *RegisterClkdivType) GetClkdiv() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterClkdivFieldClkdivMask) >> RegisterClkdivFieldClkdivShift)
}

// SetClkdiv The register value is the integer part of the frequency divider's factor.
func (r *RegisterClkdivType) SetClkdiv(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkdivFieldClkdivMask)|(uint32(value)<<RegisterClkdivFieldClkdivShift))
}

const (
	RegisterClkdivFieldFragShift = 20
	RegisterClkdivFieldFragMask  = 0xf00000
)

// GetFrag The register value is the decimal part of the frequency divider's factor.
func (r *RegisterClkdivType) GetFrag() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkdivFieldFragMask) >> RegisterClkdivFieldFragShift)
}

// SetFrag The register value is the decimal part of the frequency divider's factor.
func (r *RegisterClkdivType) SetFrag(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkdivFieldFragMask)|(uint32(value)<<RegisterClkdivFieldFragShift))
}

type RegisterAutobaudType uint32

func (r *RegisterAutobaudType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAutobaudType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAutobaudType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAutobaudType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAutobaudType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAutobaudFieldEnShift = 0
	RegisterAutobaudFieldEnMask  = 0x1
)

// GetEn This is the enable bit for detecting baudrate.
func (r *RegisterAutobaudType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAutobaudFieldEnMask) != 0
}

// SetEn This is the enable bit for detecting baudrate.
func (r *RegisterAutobaudType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAutobaudFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAutobaudFieldEnMask)
	}
}

const (
	RegisterAutobaudFieldGlitchfiltShift = 8
	RegisterAutobaudFieldGlitchfiltMask  = 0xff00
)

// GetGlitchfilt when input pulse width is lower then this value igore this pulse.this register is used in autobaud detect process.
func (r *RegisterAutobaudType) GetGlitchfilt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAutobaudFieldGlitchfiltMask) >> RegisterAutobaudFieldGlitchfiltShift)
}

// SetGlitchfilt when input pulse width is lower then this value igore this pulse.this register is used in autobaud detect process.
func (r *RegisterAutobaudType) SetGlitchfilt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAutobaudFieldGlitchfiltMask)|(uint32(value)<<RegisterAutobaudFieldGlitchfiltShift))
}

type RegisterStatusType uint32

func (r *RegisterStatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStatusFieldRxfifocntShift = 0
	RegisterStatusFieldRxfifocntMask  = 0xff
)

// GetRxfifocnt (rx_mem_cnt rxfifo_cnt) stores the byte num of valid datas in receiver's fifo. rx_mem_cnt register stores the 3 most significant bits rxfifo_cnt stores the 8 least significant bits.
func (r *RegisterStatusType) GetRxfifocnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldRxfifocntMask) >> RegisterStatusFieldRxfifocntShift)
}

const (
	RegisterStatusFieldSturxoutShift = 8
	RegisterStatusFieldSturxoutMask  = 0xf00
)

// GetSturxout This register stores the value of receiver's finite state machine. 0:RX_IDLE 1:RX_STRT 2:RX_DAT0 3:RX_DAT1 4:RX_DAT2 5:RX_DAT3 6:RX_DAT4 7:RX_DAT5 8:RX_DAT6 9:RX_DAT7 10:RX_PRTY 11:RX_STP1 12:RX_STP2 13:RX_DL1
func (r *RegisterStatusType) GetSturxout() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldSturxoutMask) >> RegisterStatusFieldSturxoutShift)
}

const (
	RegisterStatusFieldDsrnShift = 13
	RegisterStatusFieldDsrnMask  = 0x2000
)

// GetDsrn This register stores the level value of the internal uart dsr signal.
func (r *RegisterStatusType) GetDsrn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldDsrnMask) != 0
}

const (
	RegisterStatusFieldCtsnShift = 14
	RegisterStatusFieldCtsnMask  = 0x4000
)

// GetCtsn This register stores the level value of the internal uart cts signal.
func (r *RegisterStatusType) GetCtsn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldCtsnMask) != 0
}

const (
	RegisterStatusFieldRxdShift = 15
	RegisterStatusFieldRxdMask  = 0x8000
)

// GetRxd This register stores the level value of the internal uart rxd signal.
func (r *RegisterStatusType) GetRxd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldRxdMask) != 0
}

const (
	RegisterStatusFieldTxfifocntShift = 16
	RegisterStatusFieldTxfifocntMask  = 0xff0000
)

// GetTxfifocnt (tx_mem_cnt txfifo_cnt) stores the byte num of valid datas in transmitter's fifo.tx_mem_cnt stores the 3 most significant bits txfifo_cnt stores the 8 least significant bits.
func (r *RegisterStatusType) GetTxfifocnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldTxfifocntMask) >> RegisterStatusFieldTxfifocntShift)
}

const (
	RegisterStatusFieldStutxoutShift = 24
	RegisterStatusFieldStutxoutMask  = 0xf000000
)

// GetStutxout This register stores the value of transmitter's finite state machine. 0:TX_IDLE 1:TX_STRT 2:TX_DAT0 3:TX_DAT1 4:TX_DAT2 5:TX_DAT3 6:TX_DAT4 7:TX_DAT5 8:TX_DAT6 9:TX_DAT7 10:TX_PRTY 11:TX_STP1 12:TX_STP2 13:TX_DL0 14:TX_DL1
func (r *RegisterStatusType) GetStutxout() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldStutxoutMask) >> RegisterStatusFieldStutxoutShift)
}

const (
	RegisterStatusFieldDtrnShift = 29
	RegisterStatusFieldDtrnMask  = 0x20000000
)

// GetDtrn The register represent the level value of the internal uart dsr signal.
func (r *RegisterStatusType) GetDtrn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldDtrnMask) != 0
}

const (
	RegisterStatusFieldRtsnShift = 30
	RegisterStatusFieldRtsnMask  = 0x40000000
)

// GetRtsn This register represent the level value of the internal uart cts signal.
func (r *RegisterStatusType) GetRtsn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldRtsnMask) != 0
}

const (
	RegisterStatusFieldTxdShift = 31
	RegisterStatusFieldTxdMask  = 0x80000000
)

// GetTxd This register represent the level value of the internal uart rxd signal.
func (r *RegisterStatusType) GetTxd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldTxdMask) != 0
}

type RegisterConf0Type uint32

func (r *RegisterConf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterConf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterConf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterConf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterConf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterConf0FieldParityShift = 0
	RegisterConf0FieldParityMask  = 0x1
)

// GetParity This register is used to configure the parity check mode. 0:even 1:odd
func (r *RegisterConf0Type) GetParity() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldParityMask) != 0
}

// SetParity This register is used to configure the parity check mode. 0:even 1:odd
func (r *RegisterConf0Type) SetParity(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldParityMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldParityMask)
	}
}

const (
	RegisterConf0FieldParityenShift = 1
	RegisterConf0FieldParityenMask  = 0x2
)

// GetParityen Set this bit to enable uart parity check.
func (r *RegisterConf0Type) GetParityen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldParityenMask) != 0
}

// SetParityen Set this bit to enable uart parity check.
func (r *RegisterConf0Type) SetParityen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldParityenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldParityenMask)
	}
}

const (
	RegisterConf0FieldBitnumShift = 2
	RegisterConf0FieldBitnumMask  = 0xc
)

// GetBitnum This registe is used to set the length of data: 0:5bits 1:6bits 2:7bits 3:8bits
func (r *RegisterConf0Type) GetBitnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldBitnumMask) >> RegisterConf0FieldBitnumShift)
}

// SetBitnum This registe is used to set the length of data: 0:5bits 1:6bits 2:7bits 3:8bits
func (r *RegisterConf0Type) SetBitnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldBitnumMask)|(uint32(value)<<RegisterConf0FieldBitnumShift))
}

const (
	RegisterConf0FieldStopbitnumShift = 4
	RegisterConf0FieldStopbitnumMask  = 0x30
)

// GetStopbitnum This register is used to set the length of stop bit. 1:1bit 2:1.5bits 3:2bits
func (r *RegisterConf0Type) GetStopbitnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldStopbitnumMask) >> RegisterConf0FieldStopbitnumShift)
}

// SetStopbitnum This register is used to set the length of stop bit. 1:1bit 2:1.5bits 3:2bits
func (r *RegisterConf0Type) SetStopbitnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldStopbitnumMask)|(uint32(value)<<RegisterConf0FieldStopbitnumShift))
}

const (
	RegisterConf0FieldSwrtsShift = 6
	RegisterConf0FieldSwrtsMask  = 0x40
)

// GetSwrts This register is used to configure the software rts signal which is used in software flow control.
func (r *RegisterConf0Type) GetSwrts() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldSwrtsMask) != 0
}

// SetSwrts This register is used to configure the software rts signal which is used in software flow control.
func (r *RegisterConf0Type) SetSwrts(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldSwrtsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldSwrtsMask)
	}
}

const (
	RegisterConf0FieldSwdtrShift = 7
	RegisterConf0FieldSwdtrMask  = 0x80
)

// GetSwdtr This register is used to configure the software dtr signal which is used in software flow control..
func (r *RegisterConf0Type) GetSwdtr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldSwdtrMask) != 0
}

// SetSwdtr This register is used to configure the software dtr signal which is used in software flow control..
func (r *RegisterConf0Type) SetSwdtr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldSwdtrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldSwdtrMask)
	}
}

const (
	RegisterConf0FieldTxdbrkShift = 8
	RegisterConf0FieldTxdbrkMask  = 0x100
)

// GetTxdbrk Set this bit to enbale transmitter to send 0 when the process of sending data is done.
func (r *RegisterConf0Type) GetTxdbrk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldTxdbrkMask) != 0
}

// SetTxdbrk Set this bit to enbale transmitter to send 0 when the process of sending data is done.
func (r *RegisterConf0Type) SetTxdbrk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldTxdbrkMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldTxdbrkMask)
	}
}

const (
	RegisterConf0FieldIrdadplxShift = 9
	RegisterConf0FieldIrdadplxMask  = 0x200
)

// GetIrdadplx Set this bit to enable irda loopback mode.
func (r *RegisterConf0Type) GetIrdadplx() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldIrdadplxMask) != 0
}

// SetIrdadplx Set this bit to enable irda loopback mode.
func (r *RegisterConf0Type) SetIrdadplx(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldIrdadplxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldIrdadplxMask)
	}
}

const (
	RegisterConf0FieldIrdatxenShift = 10
	RegisterConf0FieldIrdatxenMask  = 0x400
)

// GetIrdatxen This is the start enable bit for irda transmitter.
func (r *RegisterConf0Type) GetIrdatxen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldIrdatxenMask) != 0
}

// SetIrdatxen This is the start enable bit for irda transmitter.
func (r *RegisterConf0Type) SetIrdatxen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldIrdatxenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldIrdatxenMask)
	}
}

const (
	RegisterConf0FieldIrdawctlShift = 11
	RegisterConf0FieldIrdawctlMask  = 0x800
)

// GetIrdawctl 1.the irda transmitter's 11th bit is the same to the 10th bit. 0.set irda transmitter's 11th bit to 0.
func (r *RegisterConf0Type) GetIrdawctl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldIrdawctlMask) != 0
}

// SetIrdawctl 1.the irda transmitter's 11th bit is the same to the 10th bit. 0.set irda transmitter's 11th bit to 0.
func (r *RegisterConf0Type) SetIrdawctl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldIrdawctlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldIrdawctlMask)
	}
}

const (
	RegisterConf0FieldIrdatxinvShift = 12
	RegisterConf0FieldIrdatxinvMask  = 0x1000
)

// GetIrdatxinv Set this bit to inverse the level value of irda transmitter's level.
func (r *RegisterConf0Type) GetIrdatxinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldIrdatxinvMask) != 0
}

// SetIrdatxinv Set this bit to inverse the level value of irda transmitter's level.
func (r *RegisterConf0Type) SetIrdatxinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldIrdatxinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldIrdatxinvMask)
	}
}

const (
	RegisterConf0FieldIrdarxinvShift = 13
	RegisterConf0FieldIrdarxinvMask  = 0x2000
)

// GetIrdarxinv Set this bit to inverse the level value of irda receiver's level.
func (r *RegisterConf0Type) GetIrdarxinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldIrdarxinvMask) != 0
}

// SetIrdarxinv Set this bit to inverse the level value of irda receiver's level.
func (r *RegisterConf0Type) SetIrdarxinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldIrdarxinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldIrdarxinvMask)
	}
}

const (
	RegisterConf0FieldLoopbackShift = 14
	RegisterConf0FieldLoopbackMask  = 0x4000
)

// GetLoopback Set this bit to enable uart loopback test mode.
func (r *RegisterConf0Type) GetLoopback() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldLoopbackMask) != 0
}

// SetLoopback Set this bit to enable uart loopback test mode.
func (r *RegisterConf0Type) SetLoopback(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldLoopbackMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldLoopbackMask)
	}
}

const (
	RegisterConf0FieldTxflowenShift = 15
	RegisterConf0FieldTxflowenMask  = 0x8000
)

// GetTxflowen Set this bit to enable transmitter's flow control function.
func (r *RegisterConf0Type) GetTxflowen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldTxflowenMask) != 0
}

// SetTxflowen Set this bit to enable transmitter's flow control function.
func (r *RegisterConf0Type) SetTxflowen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldTxflowenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldTxflowenMask)
	}
}

const (
	RegisterConf0FieldIrdaenShift = 16
	RegisterConf0FieldIrdaenMask  = 0x10000
)

// GetIrdaen Set this bit to enable irda protocol.
func (r *RegisterConf0Type) GetIrdaen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldIrdaenMask) != 0
}

// SetIrdaen Set this bit to enable irda protocol.
func (r *RegisterConf0Type) SetIrdaen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldIrdaenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldIrdaenMask)
	}
}

const (
	RegisterConf0FieldRxfiforstShift = 17
	RegisterConf0FieldRxfiforstMask  = 0x20000
)

// GetRxfiforst Set this bit to reset uart receiver's fifo.
func (r *RegisterConf0Type) GetRxfiforst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldRxfiforstMask) != 0
}

// SetRxfiforst Set this bit to reset uart receiver's fifo.
func (r *RegisterConf0Type) SetRxfiforst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldRxfiforstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldRxfiforstMask)
	}
}

const (
	RegisterConf0FieldTxfiforstShift = 18
	RegisterConf0FieldTxfiforstMask  = 0x40000
)

// GetTxfiforst Set this bit to reset uart transmitter's fifo.
func (r *RegisterConf0Type) GetTxfiforst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldTxfiforstMask) != 0
}

// SetTxfiforst Set this bit to reset uart transmitter's fifo.
func (r *RegisterConf0Type) SetTxfiforst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldTxfiforstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldTxfiforstMask)
	}
}

const (
	RegisterConf0FieldRxdinvShift = 19
	RegisterConf0FieldRxdinvMask  = 0x80000
)

// GetRxdinv Set this bit to inverse the level value of uart rxd signal.
func (r *RegisterConf0Type) GetRxdinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldRxdinvMask) != 0
}

// SetRxdinv Set this bit to inverse the level value of uart rxd signal.
func (r *RegisterConf0Type) SetRxdinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldRxdinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldRxdinvMask)
	}
}

const (
	RegisterConf0FieldCtsinvShift = 20
	RegisterConf0FieldCtsinvMask  = 0x100000
)

// GetCtsinv Set this bit to inverse the level value of uart cts signal.
func (r *RegisterConf0Type) GetCtsinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldCtsinvMask) != 0
}

// SetCtsinv Set this bit to inverse the level value of uart cts signal.
func (r *RegisterConf0Type) SetCtsinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldCtsinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldCtsinvMask)
	}
}

const (
	RegisterConf0FieldDsrinvShift = 21
	RegisterConf0FieldDsrinvMask  = 0x200000
)

// GetDsrinv Set this bit to inverse the level value of uart dsr signal.
func (r *RegisterConf0Type) GetDsrinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldDsrinvMask) != 0
}

// SetDsrinv Set this bit to inverse the level value of uart dsr signal.
func (r *RegisterConf0Type) SetDsrinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldDsrinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldDsrinvMask)
	}
}

const (
	RegisterConf0FieldTxdinvShift = 22
	RegisterConf0FieldTxdinvMask  = 0x400000
)

// GetTxdinv Set this bit to inverse the level value of uart txd signal.
func (r *RegisterConf0Type) GetTxdinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldTxdinvMask) != 0
}

// SetTxdinv Set this bit to inverse the level value of uart txd signal.
func (r *RegisterConf0Type) SetTxdinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldTxdinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldTxdinvMask)
	}
}

const (
	RegisterConf0FieldRtsinvShift = 23
	RegisterConf0FieldRtsinvMask  = 0x800000
)

// GetRtsinv Set this bit to inverse the level value of uart rts signal.
func (r *RegisterConf0Type) GetRtsinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldRtsinvMask) != 0
}

// SetRtsinv Set this bit to inverse the level value of uart rts signal.
func (r *RegisterConf0Type) SetRtsinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldRtsinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldRtsinvMask)
	}
}

const (
	RegisterConf0FieldDtrinvShift = 24
	RegisterConf0FieldDtrinvMask  = 0x1000000
)

// GetDtrinv Set this bit to inverse the level value of uart dtr signal.
func (r *RegisterConf0Type) GetDtrinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldDtrinvMask) != 0
}

// SetDtrinv Set this bit to inverse the level value of uart dtr signal.
func (r *RegisterConf0Type) SetDtrinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldDtrinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldDtrinvMask)
	}
}

const (
	RegisterConf0FieldClkenShift = 25
	RegisterConf0FieldClkenMask  = 0x2000000
)

// GetClken 1.force clock on for registers.support clock only when write registers
func (r *RegisterConf0Type) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldClkenMask) != 0
}

// SetClken 1.force clock on for registers.support clock only when write registers
func (r *RegisterConf0Type) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldClkenMask)
	}
}

const (
	RegisterConf0FieldErrwrmaskShift = 26
	RegisterConf0FieldErrwrmaskMask  = 0x4000000
)

// GetErrwrmask 1.receiver stops storing data int fifo when data is wrong. 0.receiver stores the data even if the received data is wrong.
func (r *RegisterConf0Type) GetErrwrmask() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldErrwrmaskMask) != 0
}

// SetErrwrmask 1.receiver stops storing data int fifo when data is wrong. 0.receiver stores the data even if the received data is wrong.
func (r *RegisterConf0Type) SetErrwrmask(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldErrwrmaskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldErrwrmaskMask)
	}
}

const (
	RegisterConf0FieldTickrefalwaysonShift = 27
	RegisterConf0FieldTickrefalwaysonMask  = 0x8000000
)

// GetTickrefalwayson This register is used to select the clock.1.apb clock 0:ref_tick
func (r *RegisterConf0Type) GetTickrefalwayson() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf0FieldTickrefalwaysonMask) != 0
}

// SetTickrefalwayson This register is used to select the clock.1.apb clock 0:ref_tick
func (r *RegisterConf0Type) SetTickrefalwayson(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf0FieldTickrefalwaysonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf0FieldTickrefalwaysonMask)
	}
}

type RegisterConf1Type uint32

func (r *RegisterConf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterConf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterConf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterConf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterConf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterConf1FieldRxfifofullthrhdShift = 0
	RegisterConf1FieldRxfifofullthrhdMask  = 0x7f
)

// GetRxfifofullthrhd When receiver receives more data than its threshold value.receiver will produce rxfifo_full_int_raw interrupt.the threshold value is (rx_flow_thrhd_h3 rxfifo_full_thrhd).
func (r *RegisterConf1Type) GetRxfifofullthrhd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldRxfifofullthrhdMask) >> RegisterConf1FieldRxfifofullthrhdShift)
}

// SetRxfifofullthrhd When receiver receives more data than its threshold value.receiver will produce rxfifo_full_int_raw interrupt.the threshold value is (rx_flow_thrhd_h3 rxfifo_full_thrhd).
func (r *RegisterConf1Type) SetRxfifofullthrhd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConf1FieldRxfifofullthrhdMask)|(uint32(value)<<RegisterConf1FieldRxfifofullthrhdShift))
}

const (
	RegisterConf1FieldTxfifoemptythrhdShift = 8
	RegisterConf1FieldTxfifoemptythrhdMask  = 0x7f00
)

// GetTxfifoemptythrhd when the data amount in transmitter fifo is less than its threshold value. it will produce txfifo_empty_int_raw interrupt. the threshold value is (tx_mem_empty_thrhd txfifo_empty_thrhd)
func (r *RegisterConf1Type) GetTxfifoemptythrhd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldTxfifoemptythrhdMask) >> RegisterConf1FieldTxfifoemptythrhdShift)
}

// SetTxfifoemptythrhd when the data amount in transmitter fifo is less than its threshold value. it will produce txfifo_empty_int_raw interrupt. the threshold value is (tx_mem_empty_thrhd txfifo_empty_thrhd)
func (r *RegisterConf1Type) SetTxfifoemptythrhd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConf1FieldTxfifoemptythrhdMask)|(uint32(value)<<RegisterConf1FieldTxfifoemptythrhdShift))
}

const (
	RegisterConf1FieldRxflowthrhdShift = 16
	RegisterConf1FieldRxflowthrhdMask  = 0x7f0000
)

// GetRxflowthrhd when receiver receives more data than its threshold value. receiver produce signal to tell the transmitter stop transferring data. the threshold value is (rx_flow_thrhd_h3 rx_flow_thrhd).
func (r *RegisterConf1Type) GetRxflowthrhd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldRxflowthrhdMask) >> RegisterConf1FieldRxflowthrhdShift)
}

// SetRxflowthrhd when receiver receives more data than its threshold value. receiver produce signal to tell the transmitter stop transferring data. the threshold value is (rx_flow_thrhd_h3 rx_flow_thrhd).
func (r *RegisterConf1Type) SetRxflowthrhd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConf1FieldRxflowthrhdMask)|(uint32(value)<<RegisterConf1FieldRxflowthrhdShift))
}

const (
	RegisterConf1FieldRxflowenShift = 23
	RegisterConf1FieldRxflowenMask  = 0x800000
)

// GetRxflowen This is the flow enable bit for uart receiver. 1:choose software flow control with configuring sw_rts signal
func (r *RegisterConf1Type) GetRxflowen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldRxflowenMask) != 0
}

// SetRxflowen This is the flow enable bit for uart receiver. 1:choose software flow control with configuring sw_rts signal
func (r *RegisterConf1Type) SetRxflowen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf1FieldRxflowenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf1FieldRxflowenMask)
	}
}

const (
	RegisterConf1FieldRxtoutthrhdShift = 24
	RegisterConf1FieldRxtoutthrhdMask  = 0x7f000000
)

// GetRxtoutthrhd This register is used to configure the timeout value for uart receiver receiving a byte.
func (r *RegisterConf1Type) GetRxtoutthrhd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldRxtoutthrhdMask) >> RegisterConf1FieldRxtoutthrhdShift)
}

// SetRxtoutthrhd This register is used to configure the timeout value for uart receiver receiving a byte.
func (r *RegisterConf1Type) SetRxtoutthrhd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConf1FieldRxtoutthrhdMask)|(uint32(value)<<RegisterConf1FieldRxtoutthrhdShift))
}

const (
	RegisterConf1FieldRxtoutenShift = 31
	RegisterConf1FieldRxtoutenMask  = 0x80000000
)

// GetRxtouten This is the enble bit for uart receiver's timeout function.
func (r *RegisterConf1Type) GetRxtouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConf1FieldRxtoutenMask) != 0
}

// SetRxtouten This is the enble bit for uart receiver's timeout function.
func (r *RegisterConf1Type) SetRxtouten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConf1FieldRxtoutenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConf1FieldRxtoutenMask)
	}
}

type RegisterLowpulseType uint32

func (r *RegisterLowpulseType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLowpulseType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLowpulseType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLowpulseType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLowpulseType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLowpulseFieldMincntShift = 0
	RegisterLowpulseFieldMincntMask  = 0xfffff
)

// GetMincnt This register stores the value of the minimum duration time for the low level pulse. it is used in baudrate-detect process.
func (r *RegisterLowpulseType) GetMincnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLowpulseFieldMincntMask) >> RegisterLowpulseFieldMincntShift)
}

type RegisterHighpulseType uint32

func (r *RegisterHighpulseType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHighpulseType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHighpulseType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHighpulseType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHighpulseType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHighpulseFieldMincntShift = 0
	RegisterHighpulseFieldMincntMask  = 0xfffff
)

// GetMincnt This register stores the value of the maxinum duration time for the high level pulse. it is used in baudrate-detect process.
func (r *RegisterHighpulseType) GetMincnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterHighpulseFieldMincntMask) >> RegisterHighpulseFieldMincntShift)
}

type RegisterRxdcntType uint32

func (r *RegisterRxdcntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxdcntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxdcntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxdcntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxdcntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxdcntFieldRxdedgecntShift = 0
	RegisterRxdcntFieldRxdedgecntMask  = 0x3ff
)

// GetRxdedgecnt This register stores the count of rxd edge change. it is used in baudrate-detect process.
func (r *RegisterRxdcntType) GetRxdedgecnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRxdcntFieldRxdedgecntMask) >> RegisterRxdcntFieldRxdedgecntShift)
}

type RegisterFlowconfType uint32

func (r *RegisterFlowconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFlowconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFlowconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFlowconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFlowconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFlowconfFieldSwflowconenShift = 0
	RegisterFlowconfFieldSwflowconenMask  = 0x1
)

// GetSwflowconen Set this bit to enable software flow control. it is used with register sw_xon or sw_xoff .
func (r *RegisterFlowconfType) GetSwflowconen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFlowconfFieldSwflowconenMask) != 0
}

// SetSwflowconen Set this bit to enable software flow control. it is used with register sw_xon or sw_xoff .
func (r *RegisterFlowconfType) SetSwflowconen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFlowconfFieldSwflowconenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFlowconfFieldSwflowconenMask)
	}
}

const (
	RegisterFlowconfFieldXonoffdelShift = 1
	RegisterFlowconfFieldXonoffdelMask  = 0x2
)

// GetXonoffdel Set this bit to remove flow control char from the received data.
func (r *RegisterFlowconfType) GetXonoffdel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFlowconfFieldXonoffdelMask) != 0
}

// SetXonoffdel Set this bit to remove flow control char from the received data.
func (r *RegisterFlowconfType) SetXonoffdel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFlowconfFieldXonoffdelMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFlowconfFieldXonoffdelMask)
	}
}

const (
	RegisterFlowconfFieldForcexonShift = 2
	RegisterFlowconfFieldForcexonMask  = 0x4
)

// GetForcexon Set this bit to clear ctsn to stop the transmitter from sending data.
func (r *RegisterFlowconfType) GetForcexon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFlowconfFieldForcexonMask) != 0
}

// SetForcexon Set this bit to clear ctsn to stop the transmitter from sending data.
func (r *RegisterFlowconfType) SetForcexon(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFlowconfFieldForcexonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFlowconfFieldForcexonMask)
	}
}

const (
	RegisterFlowconfFieldForcexoffShift = 3
	RegisterFlowconfFieldForcexoffMask  = 0x8
)

// GetForcexoff Set this bit to set ctsn to enable the transmitter to go on sending data.
func (r *RegisterFlowconfType) GetForcexoff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFlowconfFieldForcexoffMask) != 0
}

// SetForcexoff Set this bit to set ctsn to enable the transmitter to go on sending data.
func (r *RegisterFlowconfType) SetForcexoff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFlowconfFieldForcexoffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFlowconfFieldForcexoffMask)
	}
}

const (
	RegisterFlowconfFieldSendxonShift = 4
	RegisterFlowconfFieldSendxonMask  = 0x10
)

// GetSendxon Set this bit to send xon char. it is cleared by hardware automatically.
func (r *RegisterFlowconfType) GetSendxon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFlowconfFieldSendxonMask) != 0
}

// SetSendxon Set this bit to send xon char. it is cleared by hardware automatically.
func (r *RegisterFlowconfType) SetSendxon(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFlowconfFieldSendxonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFlowconfFieldSendxonMask)
	}
}

const (
	RegisterFlowconfFieldSendxoffShift = 5
	RegisterFlowconfFieldSendxoffMask  = 0x20
)

// GetSendxoff Set this bit to send xoff char. it is cleared by hardware automatically.
func (r *RegisterFlowconfType) GetSendxoff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFlowconfFieldSendxoffMask) != 0
}

// SetSendxoff Set this bit to send xoff char. it is cleared by hardware automatically.
func (r *RegisterFlowconfType) SetSendxoff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFlowconfFieldSendxoffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFlowconfFieldSendxoffMask)
	}
}

type RegisterSleepconfType uint32

func (r *RegisterSleepconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSleepconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSleepconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSleepconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSleepconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSleepconfFieldActivethresholdShift = 0
	RegisterSleepconfFieldActivethresholdMask  = 0x3ff
)

// GetActivethreshold When the input rxd edge changes more than this register value. the uart is active from light sleeping mode.
func (r *RegisterSleepconfType) GetActivethreshold() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSleepconfFieldActivethresholdMask) >> RegisterSleepconfFieldActivethresholdShift)
}

// SetActivethreshold When the input rxd edge changes more than this register value. the uart is active from light sleeping mode.
func (r *RegisterSleepconfType) SetActivethreshold(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSleepconfFieldActivethresholdMask)|(uint32(value)<<RegisterSleepconfFieldActivethresholdShift))
}

type RegisterSwfcconfType uint32

func (r *RegisterSwfcconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwfcconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwfcconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwfcconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwfcconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSwfcconfFieldXonthresholdShift = 0
	RegisterSwfcconfFieldXonthresholdMask  = 0xff
)

// GetXonthreshold when the data amount in receiver's fifo is more than this register value. it will send a xoff char with uart_sw_flow_con_en set to 1.
func (r *RegisterSwfcconfType) GetXonthreshold() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSwfcconfFieldXonthresholdMask) >> RegisterSwfcconfFieldXonthresholdShift)
}

// SetXonthreshold when the data amount in receiver's fifo is more than this register value. it will send a xoff char with uart_sw_flow_con_en set to 1.
func (r *RegisterSwfcconfType) SetXonthreshold(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwfcconfFieldXonthresholdMask)|(uint32(value)<<RegisterSwfcconfFieldXonthresholdShift))
}

const (
	RegisterSwfcconfFieldXoffthresholdShift = 8
	RegisterSwfcconfFieldXoffthresholdMask  = 0xff00
)

// GetXoffthreshold When the data amount in receiver's fifo is less than this register value. it will send a xon char with uart_sw_flow_con_en set to 1.
func (r *RegisterSwfcconfType) GetXoffthreshold() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSwfcconfFieldXoffthresholdMask) >> RegisterSwfcconfFieldXoffthresholdShift)
}

// SetXoffthreshold When the data amount in receiver's fifo is less than this register value. it will send a xon char with uart_sw_flow_con_en set to 1.
func (r *RegisterSwfcconfType) SetXoffthreshold(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwfcconfFieldXoffthresholdMask)|(uint32(value)<<RegisterSwfcconfFieldXoffthresholdShift))
}

const (
	RegisterSwfcconfFieldXoncharShift = 16
	RegisterSwfcconfFieldXoncharMask  = 0xff0000
)

// GetXonchar This register stores the xon flow control char.
func (r *RegisterSwfcconfType) GetXonchar() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSwfcconfFieldXoncharMask) >> RegisterSwfcconfFieldXoncharShift)
}

// SetXonchar This register stores the xon flow control char.
func (r *RegisterSwfcconfType) SetXonchar(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwfcconfFieldXoncharMask)|(uint32(value)<<RegisterSwfcconfFieldXoncharShift))
}

const (
	RegisterSwfcconfFieldXoffcharShift = 24
	RegisterSwfcconfFieldXoffcharMask  = 0xff000000
)

// GetXoffchar This register stores the xoff flow control char.
func (r *RegisterSwfcconfType) GetXoffchar() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSwfcconfFieldXoffcharMask) >> RegisterSwfcconfFieldXoffcharShift)
}

// SetXoffchar This register stores the xoff flow control char.
func (r *RegisterSwfcconfType) SetXoffchar(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwfcconfFieldXoffcharMask)|(uint32(value)<<RegisterSwfcconfFieldXoffcharShift))
}

type RegisterIdleconfType uint32

func (r *RegisterIdleconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIdleconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIdleconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIdleconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIdleconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIdleconfFieldRxidlethrhdShift = 0
	RegisterIdleconfFieldRxidlethrhdMask  = 0x3ff
)

// GetRxidlethrhd when receiver takes more time than this register value to receive a byte data. it will produce frame end signal for uhci to stop receiving data.
func (r *RegisterIdleconfType) GetRxidlethrhd() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIdleconfFieldRxidlethrhdMask) >> RegisterIdleconfFieldRxidlethrhdShift)
}

// SetRxidlethrhd when receiver takes more time than this register value to receive a byte data. it will produce frame end signal for uhci to stop receiving data.
func (r *RegisterIdleconfType) SetRxidlethrhd(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIdleconfFieldRxidlethrhdMask)|(uint32(value)<<RegisterIdleconfFieldRxidlethrhdShift))
}

const (
	RegisterIdleconfFieldTxidlenumShift = 10
	RegisterIdleconfFieldTxidlenumMask  = 0xffc00
)

// GetTxidlenum This register is used to configure the duration time between transfers.
func (r *RegisterIdleconfType) GetTxidlenum() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIdleconfFieldTxidlenumMask) >> RegisterIdleconfFieldTxidlenumShift)
}

// SetTxidlenum This register is used to configure the duration time between transfers.
func (r *RegisterIdleconfType) SetTxidlenum(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIdleconfFieldTxidlenumMask)|(uint32(value)<<RegisterIdleconfFieldTxidlenumShift))
}

const (
	RegisterIdleconfFieldTxbrknumShift = 20
	RegisterIdleconfFieldTxbrknumMask  = 0xff00000
)

// GetTxbrknum This register is used to configure the num of 0 send after the process of sending data is done. it is active when txd_brk is set to 1.
func (r *RegisterIdleconfType) GetTxbrknum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdleconfFieldTxbrknumMask) >> RegisterIdleconfFieldTxbrknumShift)
}

// SetTxbrknum This register is used to configure the num of 0 send after the process of sending data is done. it is active when txd_brk is set to 1.
func (r *RegisterIdleconfType) SetTxbrknum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIdleconfFieldTxbrknumMask)|(uint32(value)<<RegisterIdleconfFieldTxbrknumShift))
}

type RegisterRs485confType uint32

func (r *RegisterRs485confType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRs485confType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRs485confType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRs485confType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRs485confType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRs485confFieldRs485enShift = 0
	RegisterRs485confFieldRs485enMask  = 0x1
)

// GetRs485en Set this bit to choose rs485 mode.
func (r *RegisterRs485confType) GetRs485en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRs485confFieldRs485enMask) != 0
}

// SetRs485en Set this bit to choose rs485 mode.
func (r *RegisterRs485confType) SetRs485en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRs485confFieldRs485enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRs485confFieldRs485enMask)
	}
}

const (
	RegisterRs485confFieldDl0enShift = 1
	RegisterRs485confFieldDl0enMask  = 0x2
)

// GetDl0en Set this bit to delay the stop bit by 1 bit.
func (r *RegisterRs485confType) GetDl0en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRs485confFieldDl0enMask) != 0
}

// SetDl0en Set this bit to delay the stop bit by 1 bit.
func (r *RegisterRs485confType) SetDl0en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRs485confFieldDl0enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRs485confFieldDl0enMask)
	}
}

const (
	RegisterRs485confFieldDl1enShift = 2
	RegisterRs485confFieldDl1enMask  = 0x4
)

// GetDl1en Set this bit to delay the stop bit by 1 bit.
func (r *RegisterRs485confType) GetDl1en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRs485confFieldDl1enMask) != 0
}

// SetDl1en Set this bit to delay the stop bit by 1 bit.
func (r *RegisterRs485confType) SetDl1en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRs485confFieldDl1enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRs485confFieldDl1enMask)
	}
}

const (
	RegisterRs485confFieldRs485txrxenShift = 3
	RegisterRs485confFieldRs485txrxenMask  = 0x8
)

// GetRs485txrxen Set this bit to enable loopback transmitter's output data signal to receiver's input data signal.
func (r *RegisterRs485confType) GetRs485txrxen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRs485confFieldRs485txrxenMask) != 0
}

// SetRs485txrxen Set this bit to enable loopback transmitter's output data signal to receiver's input data signal.
func (r *RegisterRs485confType) SetRs485txrxen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRs485confFieldRs485txrxenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRs485confFieldRs485txrxenMask)
	}
}

const (
	RegisterRs485confFieldRs485rxbytxenShift = 4
	RegisterRs485confFieldRs485rxbytxenMask  = 0x10
)

// GetRs485rxbytxen 1: enable rs485's transmitter to send data when rs485's receiver is busy. 0:rs485's transmitter should not send data when its receiver is busy.
func (r *RegisterRs485confType) GetRs485rxbytxen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRs485confFieldRs485rxbytxenMask) != 0
}

// SetRs485rxbytxen 1: enable rs485's transmitter to send data when rs485's receiver is busy. 0:rs485's transmitter should not send data when its receiver is busy.
func (r *RegisterRs485confType) SetRs485rxbytxen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRs485confFieldRs485rxbytxenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRs485confFieldRs485rxbytxenMask)
	}
}

const (
	RegisterRs485confFieldRs485rxdlynumShift = 5
	RegisterRs485confFieldRs485rxdlynumMask  = 0x20
)

// GetRs485rxdlynum This register is used to delay the receiver's internal data signal.
func (r *RegisterRs485confType) GetRs485rxdlynum() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRs485confFieldRs485rxdlynumMask) != 0
}

// SetRs485rxdlynum This register is used to delay the receiver's internal data signal.
func (r *RegisterRs485confType) SetRs485rxdlynum(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRs485confFieldRs485rxdlynumMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRs485confFieldRs485rxdlynumMask)
	}
}

const (
	RegisterRs485confFieldRs485txdlynumShift = 6
	RegisterRs485confFieldRs485txdlynumMask  = 0x3c0
)

// GetRs485txdlynum This register is used to delay the transmitter's internal data signal.
func (r *RegisterRs485confType) GetRs485txdlynum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRs485confFieldRs485txdlynumMask) >> RegisterRs485confFieldRs485txdlynumShift)
}

// SetRs485txdlynum This register is used to delay the transmitter's internal data signal.
func (r *RegisterRs485confType) SetRs485txdlynum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRs485confFieldRs485txdlynumMask)|(uint32(value)<<RegisterRs485confFieldRs485txdlynumShift))
}

type RegisterAtcmdprecntType uint32

func (r *RegisterAtcmdprecntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAtcmdprecntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAtcmdprecntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAtcmdprecntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAtcmdprecntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAtcmdprecntFieldPreidlenumShift = 0
	RegisterAtcmdprecntFieldPreidlenumMask  = 0xffffff
)

// GetPreidlenum This register is used to configure the idle duration time before the first at_cmd is received by receiver. when the the duration is less than this register value it will not take the next data received as at_cmd char.
func (r *RegisterAtcmdprecntType) GetPreidlenum() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAtcmdprecntFieldPreidlenumMask) >> RegisterAtcmdprecntFieldPreidlenumShift)
}

// SetPreidlenum This register is used to configure the idle duration time before the first at_cmd is received by receiver. when the the duration is less than this register value it will not take the next data received as at_cmd char.
func (r *RegisterAtcmdprecntType) SetPreidlenum(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAtcmdprecntFieldPreidlenumMask)|(uint32(value)<<RegisterAtcmdprecntFieldPreidlenumShift))
}

type RegisterAtcmdpostcntType uint32

func (r *RegisterAtcmdpostcntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAtcmdpostcntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAtcmdpostcntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAtcmdpostcntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAtcmdpostcntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAtcmdpostcntFieldPostidlenumShift = 0
	RegisterAtcmdpostcntFieldPostidlenumMask  = 0xffffff
)

// GetPostidlenum This register is used to configure the duration time between the last at_cmd and the next data. when the duration is less than this register value it will not take the previous data as at_cmd char.
func (r *RegisterAtcmdpostcntType) GetPostidlenum() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAtcmdpostcntFieldPostidlenumMask) >> RegisterAtcmdpostcntFieldPostidlenumShift)
}

// SetPostidlenum This register is used to configure the duration time between the last at_cmd and the next data. when the duration is less than this register value it will not take the previous data as at_cmd char.
func (r *RegisterAtcmdpostcntType) SetPostidlenum(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAtcmdpostcntFieldPostidlenumMask)|(uint32(value)<<RegisterAtcmdpostcntFieldPostidlenumShift))
}

type RegisterAtcmdgaptoutType uint32

func (r *RegisterAtcmdgaptoutType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAtcmdgaptoutType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAtcmdgaptoutType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAtcmdgaptoutType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAtcmdgaptoutType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAtcmdgaptoutFieldRxgaptoutShift = 0
	RegisterAtcmdgaptoutFieldRxgaptoutMask  = 0xffffff
)

// GetRxgaptout This register is used to configure the duration time between the at_cmd chars. when the duration time is less than this register value it will not take the datas as continous at_cmd chars.
func (r *RegisterAtcmdgaptoutType) GetRxgaptout() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAtcmdgaptoutFieldRxgaptoutMask) >> RegisterAtcmdgaptoutFieldRxgaptoutShift)
}

// SetRxgaptout This register is used to configure the duration time between the at_cmd chars. when the duration time is less than this register value it will not take the datas as continous at_cmd chars.
func (r *RegisterAtcmdgaptoutType) SetRxgaptout(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAtcmdgaptoutFieldRxgaptoutMask)|(uint32(value)<<RegisterAtcmdgaptoutFieldRxgaptoutShift))
}

type RegisterAtcmdcharType uint32

func (r *RegisterAtcmdcharType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAtcmdcharType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAtcmdcharType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAtcmdcharType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAtcmdcharType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAtcmdcharFieldAtcmdcharShift = 0
	RegisterAtcmdcharFieldAtcmdcharMask  = 0xff
)

// GetAtcmdchar This register is used to configure the content of at_cmd char.
func (r *RegisterAtcmdcharType) GetAtcmdchar() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAtcmdcharFieldAtcmdcharMask) >> RegisterAtcmdcharFieldAtcmdcharShift)
}

// SetAtcmdchar This register is used to configure the content of at_cmd char.
func (r *RegisterAtcmdcharType) SetAtcmdchar(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAtcmdcharFieldAtcmdcharMask)|(uint32(value)<<RegisterAtcmdcharFieldAtcmdcharShift))
}

const (
	RegisterAtcmdcharFieldCharnumShift = 8
	RegisterAtcmdcharFieldCharnumMask  = 0xff00
)

// GetCharnum This register is used to configure the num of continous at_cmd chars received by receiver.
func (r *RegisterAtcmdcharType) GetCharnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAtcmdcharFieldCharnumMask) >> RegisterAtcmdcharFieldCharnumShift)
}

// SetCharnum This register is used to configure the num of continous at_cmd chars received by receiver.
func (r *RegisterAtcmdcharType) SetCharnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAtcmdcharFieldCharnumMask)|(uint32(value)<<RegisterAtcmdcharFieldCharnumShift))
}

type RegisterMemconfType uint32

func (r *RegisterMemconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMemconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMemconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMemconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMemconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMemconfFieldMempdShift = 0
	RegisterMemconfFieldMempdMask  = 0x1
)

// GetMempd Set this bit to power down mem.when reg_mem_pd registers in the 3 uarts are all set to 1 mem will enter low power mode.
func (r *RegisterMemconfType) GetMempd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMemconfFieldMempdMask) != 0
}

// SetMempd Set this bit to power down mem.when reg_mem_pd registers in the 3 uarts are all set to 1 mem will enter low power mode.
func (r *RegisterMemconfType) SetMempd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMemconfFieldMempdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMemconfFieldMempdMask)
	}
}

const (
	RegisterMemconfFieldRxsizeShift = 3
	RegisterMemconfFieldRxsizeMask  = 0x78
)

// GetRxsize This register is used to configure the amount of mem allocated to receiver's fifo. the default byte num is 128.
func (r *RegisterMemconfType) GetRxsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMemconfFieldRxsizeMask) >> RegisterMemconfFieldRxsizeShift)
}

// SetRxsize This register is used to configure the amount of mem allocated to receiver's fifo. the default byte num is 128.
func (r *RegisterMemconfType) SetRxsize(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMemconfFieldRxsizeMask)|(uint32(value)<<RegisterMemconfFieldRxsizeShift))
}

const (
	RegisterMemconfFieldTxsizeShift = 7
	RegisterMemconfFieldTxsizeMask  = 0x780
)

// GetTxsize This register is used to configure the amount of mem allocated to transmitter's fifo.the default byte num is 128.
func (r *RegisterMemconfType) GetTxsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMemconfFieldTxsizeMask) >> RegisterMemconfFieldTxsizeShift)
}

// SetTxsize This register is used to configure the amount of mem allocated to transmitter's fifo.the default byte num is 128.
func (r *RegisterMemconfType) SetTxsize(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMemconfFieldTxsizeMask)|(uint32(value)<<RegisterMemconfFieldTxsizeShift))
}

const (
	RegisterMemconfFieldRxflowthrhdh3Shift = 15
	RegisterMemconfFieldRxflowthrhdh3Mask  = 0x38000
)

// GetRxflowthrhdh3 Refer to the rx_flow_thrhd's description.
func (r *RegisterMemconfType) GetRxflowthrhdh3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMemconfFieldRxflowthrhdh3Mask) >> RegisterMemconfFieldRxflowthrhdh3Shift)
}

// SetRxflowthrhdh3 Refer to the rx_flow_thrhd's description.
func (r *RegisterMemconfType) SetRxflowthrhdh3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMemconfFieldRxflowthrhdh3Mask)|(uint32(value)<<RegisterMemconfFieldRxflowthrhdh3Shift))
}

const (
	RegisterMemconfFieldRxtoutthrhdh3Shift = 18
	RegisterMemconfFieldRxtoutthrhdh3Mask  = 0x1c0000
)

// GetRxtoutthrhdh3 Refer to the rx_tout_thrhd's description.
func (r *RegisterMemconfType) GetRxtoutthrhdh3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMemconfFieldRxtoutthrhdh3Mask) >> RegisterMemconfFieldRxtoutthrhdh3Shift)
}

// SetRxtoutthrhdh3 Refer to the rx_tout_thrhd's description.
func (r *RegisterMemconfType) SetRxtoutthrhdh3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMemconfFieldRxtoutthrhdh3Mask)|(uint32(value)<<RegisterMemconfFieldRxtoutthrhdh3Shift))
}

const (
	RegisterMemconfFieldXonthresholdh2Shift = 21
	RegisterMemconfFieldXonthresholdh2Mask  = 0x600000
)

// GetXonthresholdh2 Refer to the uart_xon_threshold's description.
func (r *RegisterMemconfType) GetXonthresholdh2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMemconfFieldXonthresholdh2Mask) >> RegisterMemconfFieldXonthresholdh2Shift)
}

// SetXonthresholdh2 Refer to the uart_xon_threshold's description.
func (r *RegisterMemconfType) SetXonthresholdh2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMemconfFieldXonthresholdh2Mask)|(uint32(value)<<RegisterMemconfFieldXonthresholdh2Shift))
}

const (
	RegisterMemconfFieldXoffthresholdh2Shift = 23
	RegisterMemconfFieldXoffthresholdh2Mask  = 0x1800000
)

// GetXoffthresholdh2 Refer to the uart_xoff_threshold's description.
func (r *RegisterMemconfType) GetXoffthresholdh2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMemconfFieldXoffthresholdh2Mask) >> RegisterMemconfFieldXoffthresholdh2Shift)
}

// SetXoffthresholdh2 Refer to the uart_xoff_threshold's description.
func (r *RegisterMemconfType) SetXoffthresholdh2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMemconfFieldXoffthresholdh2Mask)|(uint32(value)<<RegisterMemconfFieldXoffthresholdh2Shift))
}

const (
	RegisterMemconfFieldRxmemfullthrhdShift = 25
	RegisterMemconfFieldRxmemfullthrhdMask  = 0xe000000
)

// GetRxmemfullthrhd Refer to the rxfifo_full_thrhd's description.
func (r *RegisterMemconfType) GetRxmemfullthrhd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMemconfFieldRxmemfullthrhdMask) >> RegisterMemconfFieldRxmemfullthrhdShift)
}

// SetRxmemfullthrhd Refer to the rxfifo_full_thrhd's description.
func (r *RegisterMemconfType) SetRxmemfullthrhd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMemconfFieldRxmemfullthrhdMask)|(uint32(value)<<RegisterMemconfFieldRxmemfullthrhdShift))
}

const (
	RegisterMemconfFieldTxmememptythrhdShift = 28
	RegisterMemconfFieldTxmememptythrhdMask  = 0x70000000
)

// GetTxmememptythrhd Refer to txfifo_empty_thrhd's description.
func (r *RegisterMemconfType) GetTxmememptythrhd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMemconfFieldTxmememptythrhdMask) >> RegisterMemconfFieldTxmememptythrhdShift)
}

// SetTxmememptythrhd Refer to txfifo_empty_thrhd's description.
func (r *RegisterMemconfType) SetTxmememptythrhd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMemconfFieldTxmememptythrhdMask)|(uint32(value)<<RegisterMemconfFieldTxmememptythrhdShift))
}

type RegisterMemtxstatusType uint32

func (r *RegisterMemtxstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMemtxstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMemtxstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMemtxstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMemtxstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMemtxstatusFieldMemtxstatusShift = 0
	RegisterMemtxstatusFieldMemtxstatusMask  = 0xffffff
)

func (r *RegisterMemtxstatusType) GetMemtxstatus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMemtxstatusFieldMemtxstatusMask) >> RegisterMemtxstatusFieldMemtxstatusShift)
}

type RegisterMemrxstatusType uint32

func (r *RegisterMemrxstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMemrxstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMemrxstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMemrxstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMemrxstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMemrxstatusFieldMemrxstatusShift = 0
	RegisterMemrxstatusFieldMemrxstatusMask  = 0xffffff
)

// GetMemrxstatus This register stores the current uart rx mem read address and rx mem write address
func (r *RegisterMemrxstatusType) GetMemrxstatus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMemrxstatusFieldMemrxstatusMask) >> RegisterMemrxstatusFieldMemrxstatusShift)
}

const (
	RegisterMemrxstatusFieldMemrxrdaddrShift = 2
	RegisterMemrxstatusFieldMemrxrdaddrMask  = 0x1ffc
)

// GetMemrxrdaddr This register stores the rx mem read address
func (r *RegisterMemrxstatusType) GetMemrxrdaddr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterMemrxstatusFieldMemrxrdaddrMask) >> RegisterMemrxstatusFieldMemrxrdaddrShift)
}

const (
	RegisterMemrxstatusFieldMemrxwraddrShift = 13
	RegisterMemrxstatusFieldMemrxwraddrMask  = 0xffe000
)

// GetMemrxwraddr This register stores the rx mem write address
func (r *RegisterMemrxstatusType) GetMemrxwraddr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterMemrxstatusFieldMemrxwraddrMask) >> RegisterMemrxstatusFieldMemrxwraddrShift)
}

type RegisterMemcntstatusType uint32

func (r *RegisterMemcntstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMemcntstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMemcntstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMemcntstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMemcntstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMemcntstatusFieldRxmemcntShift = 0
	RegisterMemcntstatusFieldRxmemcntMask  = 0x7
)

// GetRxmemcnt Refer to the rxfifo_cnt's description.
func (r *RegisterMemcntstatusType) GetRxmemcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMemcntstatusFieldRxmemcntMask) >> RegisterMemcntstatusFieldRxmemcntShift)
}

const (
	RegisterMemcntstatusFieldTxmemcntShift = 3
	RegisterMemcntstatusFieldTxmemcntMask  = 0x38
)

// GetTxmemcnt Refer to the txfifo_cnt's description.
func (r *RegisterMemcntstatusType) GetTxmemcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMemcntstatusFieldTxmemcntMask) >> RegisterMemcntstatusFieldTxmemcntShift)
}

type RegisterPospulseType uint32

func (r *RegisterPospulseType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPospulseType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPospulseType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPospulseType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPospulseType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPospulseFieldPosedgemincntShift = 0
	RegisterPospulseFieldPosedgemincntMask  = 0xfffff
)

// GetPosedgemincnt This register stores the count of rxd posedge edge. it is used in boudrate-detect process.
func (r *RegisterPospulseType) GetPosedgemincnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPospulseFieldPosedgemincntMask) >> RegisterPospulseFieldPosedgemincntShift)
}

type RegisterNegpulseType uint32

func (r *RegisterNegpulseType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNegpulseType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNegpulseType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNegpulseType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNegpulseType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNegpulseFieldNegedgemincntShift = 0
	RegisterNegpulseFieldNegedgemincntMask  = 0xfffff
)

// GetNegedgemincnt This register stores the count of rxd negedge edge. it is used in boudrate-detect process.
func (r *RegisterNegpulseType) GetNegedgemincnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterNegpulseFieldNegedgemincntMask) >> RegisterNegpulseFieldNegedgemincntShift)
}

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

func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}

type RegisterIdType uint32

func (r *RegisterIdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIdFieldIdShift = 0
	RegisterIdFieldIdMask  = 0xffffffff
)

func (r *RegisterIdType) GetId() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIdFieldIdMask) >> RegisterIdFieldIdShift)
}

func (r *RegisterIdType) SetId(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIdFieldIdMask)|(uint32(value)<<RegisterIdFieldIdShift))
}
