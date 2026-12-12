//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && rp2040

package dma

import (
	"unsafe"
	"volatile"
)

var (
	Dma = (*_dma)(unsafe.Pointer(uintptr(0x50000000)))
)

type _dma struct {
	Ch0readaddr           RegisterCh0readaddrType
	Ch0writeaddr          RegisterCh0writeaddrType
	Ch0transcount         RegisterCh0transcountType
	Ch0ctrltrig           RegisterCh0ctrltrigType
	Ch0al1ctrl            RegisterCh0al1ctrlType
	Ch0al1readaddr        RegisterCh0al1readaddrType
	Ch0al1writeaddr       RegisterCh0al1writeaddrType
	Ch0al1transcounttrig  RegisterCh0al1transcounttrigType
	Ch0al2ctrl            RegisterCh0al2ctrlType
	Ch0al2transcount      RegisterCh0al2transcountType
	Ch0al2readaddr        RegisterCh0al2readaddrType
	Ch0al2writeaddrtrig   RegisterCh0al2writeaddrtrigType
	Ch0al3ctrl            RegisterCh0al3ctrlType
	Ch0al3writeaddr       RegisterCh0al3writeaddrType
	Ch0al3transcount      RegisterCh0al3transcountType
	Ch0al3readaddrtrig    RegisterCh0al3readaddrtrigType
	Ch1readaddr           RegisterCh1readaddrType
	Ch1writeaddr          RegisterCh1writeaddrType
	Ch1transcount         RegisterCh1transcountType
	Ch1ctrltrig           RegisterCh1ctrltrigType
	Ch1al1ctrl            RegisterCh1al1ctrlType
	Ch1al1readaddr        RegisterCh1al1readaddrType
	Ch1al1writeaddr       RegisterCh1al1writeaddrType
	Ch1al1transcounttrig  RegisterCh1al1transcounttrigType
	Ch1al2ctrl            RegisterCh1al2ctrlType
	Ch1al2transcount      RegisterCh1al2transcountType
	Ch1al2readaddr        RegisterCh1al2readaddrType
	Ch1al2writeaddrtrig   RegisterCh1al2writeaddrtrigType
	Ch1al3ctrl            RegisterCh1al3ctrlType
	Ch1al3writeaddr       RegisterCh1al3writeaddrType
	Ch1al3transcount      RegisterCh1al3transcountType
	Ch1al3readaddrtrig    RegisterCh1al3readaddrtrigType
	Ch2readaddr           RegisterCh2readaddrType
	Ch2writeaddr          RegisterCh2writeaddrType
	Ch2transcount         RegisterCh2transcountType
	Ch2ctrltrig           RegisterCh2ctrltrigType
	Ch2al1ctrl            RegisterCh2al1ctrlType
	Ch2al1readaddr        RegisterCh2al1readaddrType
	Ch2al1writeaddr       RegisterCh2al1writeaddrType
	Ch2al1transcounttrig  RegisterCh2al1transcounttrigType
	Ch2al2ctrl            RegisterCh2al2ctrlType
	Ch2al2transcount      RegisterCh2al2transcountType
	Ch2al2readaddr        RegisterCh2al2readaddrType
	Ch2al2writeaddrtrig   RegisterCh2al2writeaddrtrigType
	Ch2al3ctrl            RegisterCh2al3ctrlType
	Ch2al3writeaddr       RegisterCh2al3writeaddrType
	Ch2al3transcount      RegisterCh2al3transcountType
	Ch2al3readaddrtrig    RegisterCh2al3readaddrtrigType
	Ch3readaddr           RegisterCh3readaddrType
	Ch3writeaddr          RegisterCh3writeaddrType
	Ch3transcount         RegisterCh3transcountType
	Ch3ctrltrig           RegisterCh3ctrltrigType
	Ch3al1ctrl            RegisterCh3al1ctrlType
	Ch3al1readaddr        RegisterCh3al1readaddrType
	Ch3al1writeaddr       RegisterCh3al1writeaddrType
	Ch3al1transcounttrig  RegisterCh3al1transcounttrigType
	Ch3al2ctrl            RegisterCh3al2ctrlType
	Ch3al2transcount      RegisterCh3al2transcountType
	Ch3al2readaddr        RegisterCh3al2readaddrType
	Ch3al2writeaddrtrig   RegisterCh3al2writeaddrtrigType
	Ch3al3ctrl            RegisterCh3al3ctrlType
	Ch3al3writeaddr       RegisterCh3al3writeaddrType
	Ch3al3transcount      RegisterCh3al3transcountType
	Ch3al3readaddrtrig    RegisterCh3al3readaddrtrigType
	Ch4readaddr           RegisterCh4readaddrType
	Ch4writeaddr          RegisterCh4writeaddrType
	Ch4transcount         RegisterCh4transcountType
	Ch4ctrltrig           RegisterCh4ctrltrigType
	Ch4al1ctrl            RegisterCh4al1ctrlType
	Ch4al1readaddr        RegisterCh4al1readaddrType
	Ch4al1writeaddr       RegisterCh4al1writeaddrType
	Ch4al1transcounttrig  RegisterCh4al1transcounttrigType
	Ch4al2ctrl            RegisterCh4al2ctrlType
	Ch4al2transcount      RegisterCh4al2transcountType
	Ch4al2readaddr        RegisterCh4al2readaddrType
	Ch4al2writeaddrtrig   RegisterCh4al2writeaddrtrigType
	Ch4al3ctrl            RegisterCh4al3ctrlType
	Ch4al3writeaddr       RegisterCh4al3writeaddrType
	Ch4al3transcount      RegisterCh4al3transcountType
	Ch4al3readaddrtrig    RegisterCh4al3readaddrtrigType
	Ch5readaddr           RegisterCh5readaddrType
	Ch5writeaddr          RegisterCh5writeaddrType
	Ch5transcount         RegisterCh5transcountType
	Ch5ctrltrig           RegisterCh5ctrltrigType
	Ch5al1ctrl            RegisterCh5al1ctrlType
	Ch5al1readaddr        RegisterCh5al1readaddrType
	Ch5al1writeaddr       RegisterCh5al1writeaddrType
	Ch5al1transcounttrig  RegisterCh5al1transcounttrigType
	Ch5al2ctrl            RegisterCh5al2ctrlType
	Ch5al2transcount      RegisterCh5al2transcountType
	Ch5al2readaddr        RegisterCh5al2readaddrType
	Ch5al2writeaddrtrig   RegisterCh5al2writeaddrtrigType
	Ch5al3ctrl            RegisterCh5al3ctrlType
	Ch5al3writeaddr       RegisterCh5al3writeaddrType
	Ch5al3transcount      RegisterCh5al3transcountType
	Ch5al3readaddrtrig    RegisterCh5al3readaddrtrigType
	Ch6readaddr           RegisterCh6readaddrType
	Ch6writeaddr          RegisterCh6writeaddrType
	Ch6transcount         RegisterCh6transcountType
	Ch6ctrltrig           RegisterCh6ctrltrigType
	Ch6al1ctrl            RegisterCh6al1ctrlType
	Ch6al1readaddr        RegisterCh6al1readaddrType
	Ch6al1writeaddr       RegisterCh6al1writeaddrType
	Ch6al1transcounttrig  RegisterCh6al1transcounttrigType
	Ch6al2ctrl            RegisterCh6al2ctrlType
	Ch6al2transcount      RegisterCh6al2transcountType
	Ch6al2readaddr        RegisterCh6al2readaddrType
	Ch6al2writeaddrtrig   RegisterCh6al2writeaddrtrigType
	Ch6al3ctrl            RegisterCh6al3ctrlType
	Ch6al3writeaddr       RegisterCh6al3writeaddrType
	Ch6al3transcount      RegisterCh6al3transcountType
	Ch6al3readaddrtrig    RegisterCh6al3readaddrtrigType
	Ch7readaddr           RegisterCh7readaddrType
	Ch7writeaddr          RegisterCh7writeaddrType
	Ch7transcount         RegisterCh7transcountType
	Ch7ctrltrig           RegisterCh7ctrltrigType
	Ch7al1ctrl            RegisterCh7al1ctrlType
	Ch7al1readaddr        RegisterCh7al1readaddrType
	Ch7al1writeaddr       RegisterCh7al1writeaddrType
	Ch7al1transcounttrig  RegisterCh7al1transcounttrigType
	Ch7al2ctrl            RegisterCh7al2ctrlType
	Ch7al2transcount      RegisterCh7al2transcountType
	Ch7al2readaddr        RegisterCh7al2readaddrType
	Ch7al2writeaddrtrig   RegisterCh7al2writeaddrtrigType
	Ch7al3ctrl            RegisterCh7al3ctrlType
	Ch7al3writeaddr       RegisterCh7al3writeaddrType
	Ch7al3transcount      RegisterCh7al3transcountType
	Ch7al3readaddrtrig    RegisterCh7al3readaddrtrigType
	Ch8readaddr           RegisterCh8readaddrType
	Ch8writeaddr          RegisterCh8writeaddrType
	Ch8transcount         RegisterCh8transcountType
	Ch8ctrltrig           RegisterCh8ctrltrigType
	Ch8al1ctrl            RegisterCh8al1ctrlType
	Ch8al1readaddr        RegisterCh8al1readaddrType
	Ch8al1writeaddr       RegisterCh8al1writeaddrType
	Ch8al1transcounttrig  RegisterCh8al1transcounttrigType
	Ch8al2ctrl            RegisterCh8al2ctrlType
	Ch8al2transcount      RegisterCh8al2transcountType
	Ch8al2readaddr        RegisterCh8al2readaddrType
	Ch8al2writeaddrtrig   RegisterCh8al2writeaddrtrigType
	Ch8al3ctrl            RegisterCh8al3ctrlType
	Ch8al3writeaddr       RegisterCh8al3writeaddrType
	Ch8al3transcount      RegisterCh8al3transcountType
	Ch8al3readaddrtrig    RegisterCh8al3readaddrtrigType
	Ch9readaddr           RegisterCh9readaddrType
	Ch9writeaddr          RegisterCh9writeaddrType
	Ch9transcount         RegisterCh9transcountType
	Ch9ctrltrig           RegisterCh9ctrltrigType
	Ch9al1ctrl            RegisterCh9al1ctrlType
	Ch9al1readaddr        RegisterCh9al1readaddrType
	Ch9al1writeaddr       RegisterCh9al1writeaddrType
	Ch9al1transcounttrig  RegisterCh9al1transcounttrigType
	Ch9al2ctrl            RegisterCh9al2ctrlType
	Ch9al2transcount      RegisterCh9al2transcountType
	Ch9al2readaddr        RegisterCh9al2readaddrType
	Ch9al2writeaddrtrig   RegisterCh9al2writeaddrtrigType
	Ch9al3ctrl            RegisterCh9al3ctrlType
	Ch9al3writeaddr       RegisterCh9al3writeaddrType
	Ch9al3transcount      RegisterCh9al3transcountType
	Ch9al3readaddrtrig    RegisterCh9al3readaddrtrigType
	Ch10readaddr          RegisterCh10readaddrType
	Ch10writeaddr         RegisterCh10writeaddrType
	Ch10transcount        RegisterCh10transcountType
	Ch10ctrltrig          RegisterCh10ctrltrigType
	Ch10al1ctrl           RegisterCh10al1ctrlType
	Ch10al1readaddr       RegisterCh10al1readaddrType
	Ch10al1writeaddr      RegisterCh10al1writeaddrType
	Ch10al1transcounttrig RegisterCh10al1transcounttrigType
	Ch10al2ctrl           RegisterCh10al2ctrlType
	Ch10al2transcount     RegisterCh10al2transcountType
	Ch10al2readaddr       RegisterCh10al2readaddrType
	Ch10al2writeaddrtrig  RegisterCh10al2writeaddrtrigType
	Ch10al3ctrl           RegisterCh10al3ctrlType
	Ch10al3writeaddr      RegisterCh10al3writeaddrType
	Ch10al3transcount     RegisterCh10al3transcountType
	Ch10al3readaddrtrig   RegisterCh10al3readaddrtrigType
	Ch11readaddr          RegisterCh11readaddrType
	Ch11writeaddr         RegisterCh11writeaddrType
	Ch11transcount        RegisterCh11transcountType
	Ch11ctrltrig          RegisterCh11ctrltrigType
	Ch11al1ctrl           RegisterCh11al1ctrlType
	Ch11al1readaddr       RegisterCh11al1readaddrType
	Ch11al1writeaddr      RegisterCh11al1writeaddrType
	Ch11al1transcounttrig RegisterCh11al1transcounttrigType
	Ch11al2ctrl           RegisterCh11al2ctrlType
	Ch11al2transcount     RegisterCh11al2transcountType
	Ch11al2readaddr       RegisterCh11al2readaddrType
	Ch11al2writeaddrtrig  RegisterCh11al2writeaddrtrigType
	Ch11al3ctrl           RegisterCh11al3ctrlType
	Ch11al3writeaddr      RegisterCh11al3writeaddrType
	Ch11al3transcount     RegisterCh11al3transcountType
	Ch11al3readaddrtrig   RegisterCh11al3readaddrtrigType
	_                     [256]byte
	Intr                  RegisterIntrType
	Inte0                 RegisterInte0Type
	Intf0                 RegisterIntf0Type
	Ints0                 RegisterInts0Type
	_                     [4]byte
	Inte1                 RegisterInte1Type
	Intf1                 RegisterIntf1Type
	Ints1                 RegisterInts1Type
	Timer0                RegisterTimer0Type
	Timer1                RegisterTimer1Type
	Timer2                RegisterTimer2Type
	Timer3                RegisterTimer3Type
	Multichantrigger      RegisterMultichantriggerType
	Sniffctrl             RegisterSniffctrlType
	Sniffdata             RegisterSniffdataType
	_                     [4]byte
	Fifolevels            RegisterFifolevelsType
	Chanabort             RegisterChanabortType
	Nchannels             RegisterNchannelsType
	_                     [948]byte
	Ch0dbgctdreq          RegisterCh0dbgctdreqType
	Ch0dbgtcr             RegisterCh0dbgtcrType
	_                     [56]byte
	Ch1dbgctdreq          RegisterCh1dbgctdreqType
	Ch1dbgtcr             RegisterCh1dbgtcrType
	_                     [56]byte
	Ch2dbgctdreq          RegisterCh2dbgctdreqType
	Ch2dbgtcr             RegisterCh2dbgtcrType
	_                     [56]byte
	Ch3dbgctdreq          RegisterCh3dbgctdreqType
	Ch3dbgtcr             RegisterCh3dbgtcrType
	_                     [56]byte
	Ch4dbgctdreq          RegisterCh4dbgctdreqType
	Ch4dbgtcr             RegisterCh4dbgtcrType
	_                     [56]byte
	Ch5dbgctdreq          RegisterCh5dbgctdreqType
	Ch5dbgtcr             RegisterCh5dbgtcrType
	_                     [56]byte
	Ch6dbgctdreq          RegisterCh6dbgctdreqType
	Ch6dbgtcr             RegisterCh6dbgtcrType
	_                     [56]byte
	Ch7dbgctdreq          RegisterCh7dbgctdreqType
	Ch7dbgtcr             RegisterCh7dbgtcrType
	_                     [56]byte
	Ch8dbgctdreq          RegisterCh8dbgctdreqType
	Ch8dbgtcr             RegisterCh8dbgtcrType
	_                     [56]byte
	Ch9dbgctdreq          RegisterCh9dbgctdreqType
	Ch9dbgtcr             RegisterCh9dbgtcrType
	_                     [56]byte
	Ch10dbgctdreq         RegisterCh10dbgctdreqType
	Ch10dbgtcr            RegisterCh10dbgtcrType
	_                     [56]byte
	Ch11dbgctdreq         RegisterCh11dbgctdreqType
	Ch11dbgtcr            RegisterCh11dbgtcrType
}

// RegisterCh0readaddrType DMA Channel 0 Read Address pointer
type RegisterCh0readaddrType uint32

func (r *RegisterCh0readaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh0readaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh0readaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh0readaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh0readaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh0readaddrFieldCh0readaddrShift = 0
	RegisterCh0readaddrFieldCh0readaddrMask  = 0xffffffff
)

// GetCh0readaddr This register updates automatically each time a read completes. The current value is the next address to be read by this channel.
func (r *RegisterCh0readaddrType) GetCh0readaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh0readaddrFieldCh0readaddrMask) >> RegisterCh0readaddrFieldCh0readaddrShift)
}

// SetCh0readaddr This register updates automatically each time a read completes. The current value is the next address to be read by this channel.
func (r *RegisterCh0readaddrType) SetCh0readaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh0readaddrFieldCh0readaddrMask)|(uint32(value)<<RegisterCh0readaddrFieldCh0readaddrShift))
}

// RegisterCh0writeaddrType DMA Channel 0 Write Address pointer
type RegisterCh0writeaddrType uint32

func (r *RegisterCh0writeaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh0writeaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh0writeaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh0writeaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh0writeaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh0writeaddrFieldCh0writeaddrShift = 0
	RegisterCh0writeaddrFieldCh0writeaddrMask  = 0xffffffff
)

// GetCh0writeaddr This register updates automatically each time a write completes. The current value is the next address to be written by this channel.
func (r *RegisterCh0writeaddrType) GetCh0writeaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh0writeaddrFieldCh0writeaddrMask) >> RegisterCh0writeaddrFieldCh0writeaddrShift)
}

// SetCh0writeaddr This register updates automatically each time a write completes. The current value is the next address to be written by this channel.
func (r *RegisterCh0writeaddrType) SetCh0writeaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh0writeaddrFieldCh0writeaddrMask)|(uint32(value)<<RegisterCh0writeaddrFieldCh0writeaddrShift))
}

// RegisterCh0transcountType DMA Channel 0 Transfer Count
type RegisterCh0transcountType uint32

func (r *RegisterCh0transcountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh0transcountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh0transcountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh0transcountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh0transcountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh0transcountFieldCh0transcountShift = 0
	RegisterCh0transcountFieldCh0transcountMask  = 0xffffffff
)

// GetCh0transcount Program the number of bus transfers a channel will perform before halting. Note that, if transfers are larger than one byte in size, this is not equal to the number of bytes transferred (see CTRL_DATA_SIZE). When the channel is active, reading this register shows the number of transfers remaining, updating automatically each time a write transfer completes. Writing this register sets the RELOAD value for the transfer counter. Each time this channel is triggered, the RELOAD value is copied into the live transfer counter. The channel can be started multiple times, and will perform the same number of transfers each time, as programmed by most recent write. The RELOAD value can be observed at CHx_DBG_TCR. If TRANS_COUNT is used as a trigger, the written value is used immediately as the length of the new transfer sequence, as well as being written to RELOAD.
func (r *RegisterCh0transcountType) GetCh0transcount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh0transcountFieldCh0transcountMask) >> RegisterCh0transcountFieldCh0transcountShift)
}

// SetCh0transcount Program the number of bus transfers a channel will perform before halting. Note that, if transfers are larger than one byte in size, this is not equal to the number of bytes transferred (see CTRL_DATA_SIZE). When the channel is active, reading this register shows the number of transfers remaining, updating automatically each time a write transfer completes. Writing this register sets the RELOAD value for the transfer counter. Each time this channel is triggered, the RELOAD value is copied into the live transfer counter. The channel can be started multiple times, and will perform the same number of transfers each time, as programmed by most recent write. The RELOAD value can be observed at CHx_DBG_TCR. If TRANS_COUNT is used as a trigger, the written value is used immediately as the length of the new transfer sequence, as well as being written to RELOAD.
func (r *RegisterCh0transcountType) SetCh0transcount(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh0transcountFieldCh0transcountMask)|(uint32(value)<<RegisterCh0transcountFieldCh0transcountShift))
}

// RegisterCh0ctrltrigType DMA Channel 0 Control and Status
type RegisterCh0ctrltrigType uint32

func (r *RegisterCh0ctrltrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh0ctrltrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCh0ctrltrigType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCh0ctrltrigType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)&^mask)
}

func (r *RegisterCh0ctrltrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh0ctrltrigFieldEnShift = 0
	RegisterCh0ctrltrigFieldEnMask  = 0x1
)

// GetEn DMA Channel Enable. When 1, the channel will respond to triggering events, which will cause it to become BUSY and start transferring data. When 0, the channel will ignore triggers, stop issuing transfers, and pause the current transfer sequence (i.e. BUSY will remain high if already high)
func (r *RegisterCh0ctrltrigType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0ctrltrigFieldEnMask) != 0
}

// SetEn DMA Channel Enable. When 1, the channel will respond to triggering events, which will cause it to become BUSY and start transferring data. When 0, the channel will ignore triggers, stop issuing transfers, and pause the current transfer sequence (i.e. BUSY will remain high if already high)
func (r *RegisterCh0ctrltrigType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffe)|RegisterCh0ctrltrigFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffe)&^RegisterCh0ctrltrigFieldEnMask)
	}
}

const (
	RegisterCh0ctrltrigFieldHighpriorityShift = 1
	RegisterCh0ctrltrigFieldHighpriorityMask  = 0x2
)

// GetHighpriority HIGH_PRIORITY gives a channel preferential treatment in issue scheduling: in each scheduling round, all high priority channels are considered first, and then only a single low priority channel, before returning to the high priority channels. This only affects the order in which the DMA schedules channels. The DMA's bus priority is not changed. If the DMA is not saturated then a low priority channel will see no loss of throughput.
func (r *RegisterCh0ctrltrigType) GetHighpriority() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0ctrltrigFieldHighpriorityMask) != 0
}

// SetHighpriority HIGH_PRIORITY gives a channel preferential treatment in issue scheduling: in each scheduling round, all high priority channels are considered first, and then only a single low priority channel, before returning to the high priority channels. This only affects the order in which the DMA schedules channels. The DMA's bus priority is not changed. If the DMA is not saturated then a low priority channel will see no loss of throughput.
func (r *RegisterCh0ctrltrigType) SetHighpriority(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffd)|RegisterCh0ctrltrigFieldHighpriorityMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffd)&^RegisterCh0ctrltrigFieldHighpriorityMask)
	}
}

type RegisterCh0ctrltrigFieldData_sizeEnumType uint8

const (
	RegisterCh0ctrltrigFieldDatasizeEnumSize_byte     RegisterCh0ctrltrigFieldData_sizeEnumType = 0x0
	RegisterCh0ctrltrigFieldDatasizeEnumSize_halfword RegisterCh0ctrltrigFieldData_sizeEnumType = 0x1
	RegisterCh0ctrltrigFieldDatasizeEnumSize_word     RegisterCh0ctrltrigFieldData_sizeEnumType = 0x2

	RegisterCh0ctrltrigFieldDatasizeShift = 2
	RegisterCh0ctrltrigFieldDatasizeMask  = 0xc
)

// GetDatasize Set the size of each bus transfer (byte/halfword/word). READ_ADDR and WRITE_ADDR advance by this amount (1/2/4 bytes) with each transfer.
func (r *RegisterCh0ctrltrigType) GetDatasize() RegisterCh0ctrltrigFieldData_sizeEnumType {
	return RegisterCh0ctrltrigFieldData_sizeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh0ctrltrigFieldDatasizeMask) >> RegisterCh0ctrltrigFieldDatasizeShift)
}

// SetDatasize Set the size of each bus transfer (byte/halfword/word). READ_ADDR and WRITE_ADDR advance by this amount (1/2/4 bytes) with each transfer.
func (r *RegisterCh0ctrltrigType) SetDatasize(value RegisterCh0ctrltrigFieldData_sizeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffff3)|(uint32(value)<<RegisterCh0ctrltrigFieldDatasizeShift))
}

const (
	RegisterCh0ctrltrigFieldIncrreadShift = 4
	RegisterCh0ctrltrigFieldIncrreadMask  = 0x10
)

// GetIncrread If 1, the read address increments with each transfer. If 0, each read is directed to the same, initial address. Generally this should be disabled for peripheral-to-memory transfers.
func (r *RegisterCh0ctrltrigType) GetIncrread() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0ctrltrigFieldIncrreadMask) != 0
}

// SetIncrread If 1, the read address increments with each transfer. If 0, each read is directed to the same, initial address. Generally this should be disabled for peripheral-to-memory transfers.
func (r *RegisterCh0ctrltrigType) SetIncrread(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffef)|RegisterCh0ctrltrigFieldIncrreadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffef)&^RegisterCh0ctrltrigFieldIncrreadMask)
	}
}

const (
	RegisterCh0ctrltrigFieldIncrwriteShift = 5
	RegisterCh0ctrltrigFieldIncrwriteMask  = 0x20
)

// GetIncrwrite If 1, the write address increments with each transfer. If 0, each write is directed to the same, initial address. Generally this should be disabled for memory-to-peripheral transfers.
func (r *RegisterCh0ctrltrigType) GetIncrwrite() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0ctrltrigFieldIncrwriteMask) != 0
}

// SetIncrwrite If 1, the write address increments with each transfer. If 0, each write is directed to the same, initial address. Generally this should be disabled for memory-to-peripheral transfers.
func (r *RegisterCh0ctrltrigType) SetIncrwrite(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffdf)|RegisterCh0ctrltrigFieldIncrwriteMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffdf)&^RegisterCh0ctrltrigFieldIncrwriteMask)
	}
}

type RegisterCh0ctrltrigFieldRing_sizeEnumType uint8

const (
	RegisterCh0ctrltrigFieldRingsizeEnumRing_none RegisterCh0ctrltrigFieldRing_sizeEnumType = 0x0

	RegisterCh0ctrltrigFieldRingsizeShift = 6
	RegisterCh0ctrltrigFieldRingsizeMask  = 0x3c0
)

// GetRingsize Size of address wrap region. If 0, don't wrap. For values n > 0, only the lower n bits of the address will change. This wraps the address on a (1 << n) byte boundary, facilitating access to naturally-aligned ring buffers. Ring sizes between 2 and 32768 bytes are possible. This can apply to either read or write addresses, based on value of RING_SEL.
func (r *RegisterCh0ctrltrigType) GetRingsize() RegisterCh0ctrltrigFieldRing_sizeEnumType {
	return RegisterCh0ctrltrigFieldRing_sizeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh0ctrltrigFieldRingsizeMask) >> RegisterCh0ctrltrigFieldRingsizeShift)
}

// SetRingsize Size of address wrap region. If 0, don't wrap. For values n > 0, only the lower n bits of the address will change. This wraps the address on a (1 << n) byte boundary, facilitating access to naturally-aligned ring buffers. Ring sizes between 2 and 32768 bytes are possible. This can apply to either read or write addresses, based on value of RING_SEL.
func (r *RegisterCh0ctrltrigType) SetRingsize(value RegisterCh0ctrltrigFieldRing_sizeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffc3f)|(uint32(value)<<RegisterCh0ctrltrigFieldRingsizeShift))
}

const (
	RegisterCh0ctrltrigFieldRingselShift = 10
	RegisterCh0ctrltrigFieldRingselMask  = 0x400
)

// GetRingsel Select whether RING_SIZE applies to read or write addresses. If 0, read addresses are wrapped on a (1 << RING_SIZE) boundary. If 1, write addresses are wrapped.
func (r *RegisterCh0ctrltrigType) GetRingsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0ctrltrigFieldRingselMask) != 0
}

// SetRingsel Select whether RING_SIZE applies to read or write addresses. If 0, read addresses are wrapped on a (1 << RING_SIZE) boundary. If 1, write addresses are wrapped.
func (r *RegisterCh0ctrltrigType) SetRingsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffbff)|RegisterCh0ctrltrigFieldRingselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffbff)&^RegisterCh0ctrltrigFieldRingselMask)
	}
}

const (
	RegisterCh0ctrltrigFieldChaintoShift = 11
	RegisterCh0ctrltrigFieldChaintoMask  = 0x7800
)

// GetChainto When this channel completes, it will trigger the channel indicated by CHAIN_TO. Disable by setting CHAIN_TO = _(this channel)_.
func (r *RegisterCh0ctrltrigType) GetChainto() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh0ctrltrigFieldChaintoMask) >> RegisterCh0ctrltrigFieldChaintoShift)
}

// SetChainto When this channel completes, it will trigger the channel indicated by CHAIN_TO. Disable by setting CHAIN_TO = _(this channel)_.
func (r *RegisterCh0ctrltrigType) SetChainto(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xff87ff)|(uint32(value)<<RegisterCh0ctrltrigFieldChaintoShift))
}

type RegisterCh0ctrltrigFieldTreq_selEnumType uint8

const (
	// RegisterCh0ctrltrigFieldTreqselEnumPio0_tx0 Select PIO0's TX FIFO 0 as TREQ
	RegisterCh0ctrltrigFieldTreqselEnumPio0_tx0 RegisterCh0ctrltrigFieldTreq_selEnumType = 0x0

	// RegisterCh0ctrltrigFieldTreqselEnumPio0_tx1 Select PIO0's TX FIFO 1 as TREQ
	RegisterCh0ctrltrigFieldTreqselEnumPio0_tx1 RegisterCh0ctrltrigFieldTreq_selEnumType = 0x1

	// RegisterCh0ctrltrigFieldTreqselEnumPio0_tx2 Select PIO0's TX FIFO 2 as TREQ
	RegisterCh0ctrltrigFieldTreqselEnumPio0_tx2 RegisterCh0ctrltrigFieldTreq_selEnumType = 0x2

	// RegisterCh0ctrltrigFieldTreqselEnumPio0_tx3 Select PIO0's TX FIFO 3 as TREQ
	RegisterCh0ctrltrigFieldTreqselEnumPio0_tx3 RegisterCh0ctrltrigFieldTreq_selEnumType = 0x3

	// RegisterCh0ctrltrigFieldTreqselEnumPio0_rx0 Select PIO0's RX FIFO 0 as TREQ
	RegisterCh0ctrltrigFieldTreqselEnumPio0_rx0 RegisterCh0ctrltrigFieldTreq_selEnumType = 0x4

	// RegisterCh0ctrltrigFieldTreqselEnumPio0_rx1 Select PIO0's RX FIFO 1 as TREQ
	RegisterCh0ctrltrigFieldTreqselEnumPio0_rx1 RegisterCh0ctrltrigFieldTreq_selEnumType = 0x5

	// RegisterCh0ctrltrigFieldTreqselEnumPio0_rx2 Select PIO0's RX FIFO 2 as TREQ
	RegisterCh0ctrltrigFieldTreqselEnumPio0_rx2 RegisterCh0ctrltrigFieldTreq_selEnumType = 0x6

	// RegisterCh0ctrltrigFieldTreqselEnumPio0_rx3 Select PIO0's RX FIFO 3 as TREQ
	RegisterCh0ctrltrigFieldTreqselEnumPio0_rx3 RegisterCh0ctrltrigFieldTreq_selEnumType = 0x7

	// RegisterCh0ctrltrigFieldTreqselEnumPio1_tx0 Select PIO1's TX FIFO 0 as TREQ
	RegisterCh0ctrltrigFieldTreqselEnumPio1_tx0 RegisterCh0ctrltrigFieldTreq_selEnumType = 0x8

	// RegisterCh0ctrltrigFieldTreqselEnumPio1_tx1 Select PIO1's TX FIFO 1 as TREQ
	RegisterCh0ctrltrigFieldTreqselEnumPio1_tx1 RegisterCh0ctrltrigFieldTreq_selEnumType = 0x9

	// RegisterCh0ctrltrigFieldTreqselEnumPio1_tx2 Select PIO1's TX FIFO 2 as TREQ
	RegisterCh0ctrltrigFieldTreqselEnumPio1_tx2 RegisterCh0ctrltrigFieldTreq_selEnumType = 0xa

	// RegisterCh0ctrltrigFieldTreqselEnumPio1_tx3 Select PIO1's TX FIFO 3 as TREQ
	RegisterCh0ctrltrigFieldTreqselEnumPio1_tx3 RegisterCh0ctrltrigFieldTreq_selEnumType = 0xb

	// RegisterCh0ctrltrigFieldTreqselEnumPio1_rx0 Select PIO1's RX FIFO 0 as TREQ
	RegisterCh0ctrltrigFieldTreqselEnumPio1_rx0 RegisterCh0ctrltrigFieldTreq_selEnumType = 0xc

	// RegisterCh0ctrltrigFieldTreqselEnumPio1_rx1 Select PIO1's RX FIFO 1 as TREQ
	RegisterCh0ctrltrigFieldTreqselEnumPio1_rx1 RegisterCh0ctrltrigFieldTreq_selEnumType = 0xd

	// RegisterCh0ctrltrigFieldTreqselEnumPio1_rx2 Select PIO1's RX FIFO 2 as TREQ
	RegisterCh0ctrltrigFieldTreqselEnumPio1_rx2 RegisterCh0ctrltrigFieldTreq_selEnumType = 0xe

	// RegisterCh0ctrltrigFieldTreqselEnumPio1_rx3 Select PIO1's RX FIFO 3 as TREQ
	RegisterCh0ctrltrigFieldTreqselEnumPio1_rx3 RegisterCh0ctrltrigFieldTreq_selEnumType = 0xf

	// RegisterCh0ctrltrigFieldTreqselEnumSpi0_tx Select SPI0's TX FIFO as TREQ
	RegisterCh0ctrltrigFieldTreqselEnumSpi0_tx RegisterCh0ctrltrigFieldTreq_selEnumType = 0x10

	// RegisterCh0ctrltrigFieldTreqselEnumSpi0_rx Select SPI0's RX FIFO as TREQ
	RegisterCh0ctrltrigFieldTreqselEnumSpi0_rx RegisterCh0ctrltrigFieldTreq_selEnumType = 0x11

	// RegisterCh0ctrltrigFieldTreqselEnumSpi1_tx Select SPI1's TX FIFO as TREQ
	RegisterCh0ctrltrigFieldTreqselEnumSpi1_tx RegisterCh0ctrltrigFieldTreq_selEnumType = 0x12

	// RegisterCh0ctrltrigFieldTreqselEnumSpi1_rx Select SPI1's RX FIFO as TREQ
	RegisterCh0ctrltrigFieldTreqselEnumSpi1_rx RegisterCh0ctrltrigFieldTreq_selEnumType = 0x13

	// RegisterCh0ctrltrigFieldTreqselEnumUart0_tx Select UART0's TX FIFO as TREQ
	RegisterCh0ctrltrigFieldTreqselEnumUart0_tx RegisterCh0ctrltrigFieldTreq_selEnumType = 0x14

	// RegisterCh0ctrltrigFieldTreqselEnumUart0_rx Select UART0's RX FIFO as TREQ
	RegisterCh0ctrltrigFieldTreqselEnumUart0_rx RegisterCh0ctrltrigFieldTreq_selEnumType = 0x15

	// RegisterCh0ctrltrigFieldTreqselEnumUart1_tx Select UART1's TX FIFO as TREQ
	RegisterCh0ctrltrigFieldTreqselEnumUart1_tx RegisterCh0ctrltrigFieldTreq_selEnumType = 0x16

	// RegisterCh0ctrltrigFieldTreqselEnumUart1_rx Select UART1's RX FIFO as TREQ
	RegisterCh0ctrltrigFieldTreqselEnumUart1_rx RegisterCh0ctrltrigFieldTreq_selEnumType = 0x17

	// RegisterCh0ctrltrigFieldTreqselEnumPwm_wrap0 Select PWM Counter 0's Wrap Value as TREQ
	RegisterCh0ctrltrigFieldTreqselEnumPwm_wrap0 RegisterCh0ctrltrigFieldTreq_selEnumType = 0x18

	// RegisterCh0ctrltrigFieldTreqselEnumPwm_wrap1 Select PWM Counter 1's Wrap Value as TREQ
	RegisterCh0ctrltrigFieldTreqselEnumPwm_wrap1 RegisterCh0ctrltrigFieldTreq_selEnumType = 0x19

	// RegisterCh0ctrltrigFieldTreqselEnumPwm_wrap2 Select PWM Counter 2's Wrap Value as TREQ
	RegisterCh0ctrltrigFieldTreqselEnumPwm_wrap2 RegisterCh0ctrltrigFieldTreq_selEnumType = 0x1a

	// RegisterCh0ctrltrigFieldTreqselEnumPwm_wrap3 Select PWM Counter 3's Wrap Value as TREQ
	RegisterCh0ctrltrigFieldTreqselEnumPwm_wrap3 RegisterCh0ctrltrigFieldTreq_selEnumType = 0x1b

	// RegisterCh0ctrltrigFieldTreqselEnumPwm_wrap4 Select PWM Counter 4's Wrap Value as TREQ
	RegisterCh0ctrltrigFieldTreqselEnumPwm_wrap4 RegisterCh0ctrltrigFieldTreq_selEnumType = 0x1c

	// RegisterCh0ctrltrigFieldTreqselEnumPwm_wrap5 Select PWM Counter 5's Wrap Value as TREQ
	RegisterCh0ctrltrigFieldTreqselEnumPwm_wrap5 RegisterCh0ctrltrigFieldTreq_selEnumType = 0x1d

	// RegisterCh0ctrltrigFieldTreqselEnumPwm_wrap6 Select PWM Counter 6's Wrap Value as TREQ
	RegisterCh0ctrltrigFieldTreqselEnumPwm_wrap6 RegisterCh0ctrltrigFieldTreq_selEnumType = 0x1e

	// RegisterCh0ctrltrigFieldTreqselEnumPwm_wrap7 Select PWM Counter 7's Wrap Value as TREQ
	RegisterCh0ctrltrigFieldTreqselEnumPwm_wrap7 RegisterCh0ctrltrigFieldTreq_selEnumType = 0x1f

	// RegisterCh0ctrltrigFieldTreqselEnumI2c0_tx Select I2C0's TX FIFO as TREQ
	RegisterCh0ctrltrigFieldTreqselEnumI2c0_tx RegisterCh0ctrltrigFieldTreq_selEnumType = 0x20

	// RegisterCh0ctrltrigFieldTreqselEnumI2c0_rx Select I2C0's RX FIFO as TREQ
	RegisterCh0ctrltrigFieldTreqselEnumI2c0_rx RegisterCh0ctrltrigFieldTreq_selEnumType = 0x21

	// RegisterCh0ctrltrigFieldTreqselEnumI2c1_tx Select I2C1's TX FIFO as TREQ
	RegisterCh0ctrltrigFieldTreqselEnumI2c1_tx RegisterCh0ctrltrigFieldTreq_selEnumType = 0x22

	// RegisterCh0ctrltrigFieldTreqselEnumI2c1_rx Select I2C1's RX FIFO as TREQ
	RegisterCh0ctrltrigFieldTreqselEnumI2c1_rx RegisterCh0ctrltrigFieldTreq_selEnumType = 0x23

	// RegisterCh0ctrltrigFieldTreqselEnumAdc Select the ADC as TREQ
	RegisterCh0ctrltrigFieldTreqselEnumAdc RegisterCh0ctrltrigFieldTreq_selEnumType = 0x24

	// RegisterCh0ctrltrigFieldTreqselEnumXip_stream Select the XIP Streaming FIFO as TREQ
	RegisterCh0ctrltrigFieldTreqselEnumXip_stream RegisterCh0ctrltrigFieldTreq_selEnumType = 0x25

	// RegisterCh0ctrltrigFieldTreqselEnumXip_ssitx Select the XIP SSI TX FIFO as TREQ
	RegisterCh0ctrltrigFieldTreqselEnumXip_ssitx RegisterCh0ctrltrigFieldTreq_selEnumType = 0x26

	// RegisterCh0ctrltrigFieldTreqselEnumXip_ssirx Select the XIP SSI RX FIFO as TREQ
	RegisterCh0ctrltrigFieldTreqselEnumXip_ssirx RegisterCh0ctrltrigFieldTreq_selEnumType = 0x27

	// RegisterCh0ctrltrigFieldTreqselEnumTimer0 Select Timer 0 as TREQ
	RegisterCh0ctrltrigFieldTreqselEnumTimer0 RegisterCh0ctrltrigFieldTreq_selEnumType = 0x3b

	// RegisterCh0ctrltrigFieldTreqselEnumTimer1 Select Timer 1 as TREQ
	RegisterCh0ctrltrigFieldTreqselEnumTimer1 RegisterCh0ctrltrigFieldTreq_selEnumType = 0x3c

	// RegisterCh0ctrltrigFieldTreqselEnumTimer2 Select Timer 2 as TREQ (Optional)
	RegisterCh0ctrltrigFieldTreqselEnumTimer2 RegisterCh0ctrltrigFieldTreq_selEnumType = 0x3d

	// RegisterCh0ctrltrigFieldTreqselEnumTimer3 Select Timer 3 as TREQ (Optional)
	RegisterCh0ctrltrigFieldTreqselEnumTimer3 RegisterCh0ctrltrigFieldTreq_selEnumType = 0x3e

	// RegisterCh0ctrltrigFieldTreqselEnumPermanent Permanent request, for unpaced transfers.
	RegisterCh0ctrltrigFieldTreqselEnumPermanent RegisterCh0ctrltrigFieldTreq_selEnumType = 0x3f

	RegisterCh0ctrltrigFieldTreqselShift = 15
	RegisterCh0ctrltrigFieldTreqselMask  = 0x1f8000
)

// GetTreqsel Select a Transfer Request signal. The channel uses the transfer request signal to pace its data transfer rate. Sources for TREQ signals are internal (TIMERS) or external (DREQ, a Data Request from the system). 0x0 to 0x3a -> select DREQ n as TREQ
func (r *RegisterCh0ctrltrigType) GetTreqsel() RegisterCh0ctrltrigFieldTreq_selEnumType {
	return RegisterCh0ctrltrigFieldTreq_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh0ctrltrigFieldTreqselMask) >> RegisterCh0ctrltrigFieldTreqselShift)
}

// SetTreqsel Select a Transfer Request signal. The channel uses the transfer request signal to pace its data transfer rate. Sources for TREQ signals are internal (TIMERS) or external (DREQ, a Data Request from the system). 0x0 to 0x3a -> select DREQ n as TREQ
func (r *RegisterCh0ctrltrigType) SetTreqsel(value RegisterCh0ctrltrigFieldTreq_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xe07fff)|(uint32(value)<<RegisterCh0ctrltrigFieldTreqselShift))
}

const (
	RegisterCh0ctrltrigFieldIrqquietShift = 21
	RegisterCh0ctrltrigFieldIrqquietMask  = 0x200000
)

// GetIrqquiet In QUIET mode, the channel does not generate IRQs at the end of every transfer block. Instead, an IRQ is raised when NULL is written to a trigger register, indicating the end of a control block chain. This reduces the number of interrupts to be serviced by the CPU when transferring a DMA chain of many small control blocks.
func (r *RegisterCh0ctrltrigType) GetIrqquiet() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0ctrltrigFieldIrqquietMask) != 0
}

// SetIrqquiet In QUIET mode, the channel does not generate IRQs at the end of every transfer block. Instead, an IRQ is raised when NULL is written to a trigger register, indicating the end of a control block chain. This reduces the number of interrupts to be serviced by the CPU when transferring a DMA chain of many small control blocks.
func (r *RegisterCh0ctrltrigType) SetIrqquiet(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdfffff)|RegisterCh0ctrltrigFieldIrqquietMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdfffff)&^RegisterCh0ctrltrigFieldIrqquietMask)
	}
}

const (
	RegisterCh0ctrltrigFieldBswapShift = 22
	RegisterCh0ctrltrigFieldBswapMask  = 0x400000
)

// GetBswap Apply byte-swap transformation to DMA data. For byte data, this has no effect. For halfword data, the two bytes of each halfword are swapped. For word data, the four bytes of each word are swapped to reverse order.
func (r *RegisterCh0ctrltrigType) GetBswap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0ctrltrigFieldBswapMask) != 0
}

// SetBswap Apply byte-swap transformation to DMA data. For byte data, this has no effect. For halfword data, the two bytes of each halfword are swapped. For word data, the four bytes of each word are swapped to reverse order.
func (r *RegisterCh0ctrltrigType) SetBswap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbfffff)|RegisterCh0ctrltrigFieldBswapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbfffff)&^RegisterCh0ctrltrigFieldBswapMask)
	}
}

const (
	RegisterCh0ctrltrigFieldSniffenShift = 23
	RegisterCh0ctrltrigFieldSniffenMask  = 0x800000
)

// GetSniffen If 1, this channel's data transfers are visible to the sniff hardware, and each transfer will advance the state of the checksum. This only applies if the sniff hardware is enabled, and has this channel selected. This allows checksum to be enabled or disabled on a per-control- block basis.
func (r *RegisterCh0ctrltrigType) GetSniffen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0ctrltrigFieldSniffenMask) != 0
}

// SetSniffen If 1, this channel's data transfers are visible to the sniff hardware, and each transfer will advance the state of the checksum. This only applies if the sniff hardware is enabled, and has this channel selected. This allows checksum to be enabled or disabled on a per-control- block basis.
func (r *RegisterCh0ctrltrigType) SetSniffen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fffff)|RegisterCh0ctrltrigFieldSniffenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fffff)&^RegisterCh0ctrltrigFieldSniffenMask)
	}
}

const (
	RegisterCh0ctrltrigFieldBusyShift = 24
	RegisterCh0ctrltrigFieldBusyMask  = 0x1000000
)

// GetBusy This flag goes high when the channel starts a new transfer sequence, and low when the last transfer of that sequence completes. Clearing EN while BUSY is high pauses the channel, and BUSY will stay high while paused. To terminate a sequence early (and clear the BUSY flag), see CHAN_ABORT.
func (r *RegisterCh0ctrltrigType) GetBusy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0ctrltrigFieldBusyMask) != 0
}

const (
	RegisterCh0ctrltrigFieldWriteerrorShift = 29
	RegisterCh0ctrltrigFieldWriteerrorMask  = 0x20000000
)

// GetWriteerror If 1, the channel received a write bus error. Write one to clear. WRITE_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 5 transfers later)
func (r *RegisterCh0ctrltrigType) GetWriteerror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0ctrltrigFieldWriteerrorMask) != 0
}

// ClearWriteerror If 1, the channel received a write bus error. Write one to clear. WRITE_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 5 transfers later)
//
// ClearWriteerror clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCh0ctrltrigType) ClearWriteerror() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)|RegisterCh0ctrltrigFieldWriteerrorMask)
}

const (
	RegisterCh0ctrltrigFieldReaderrorShift = 30
	RegisterCh0ctrltrigFieldReaderrorMask  = 0x40000000
)

// GetReaderror If 1, the channel received a read bus error. Write one to clear. READ_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 3 transfers later)
func (r *RegisterCh0ctrltrigType) GetReaderror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0ctrltrigFieldReaderrorMask) != 0
}

// ClearReaderror If 1, the channel received a read bus error. Write one to clear. READ_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 3 transfers later)
//
// ClearReaderror clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCh0ctrltrigType) ClearReaderror() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)|RegisterCh0ctrltrigFieldReaderrorMask)
}

const (
	RegisterCh0ctrltrigFieldAhberrorShift = 31
	RegisterCh0ctrltrigFieldAhberrorMask  = 0x80000000
)

// GetAhberror Logical OR of the READ_ERROR and WRITE_ERROR flags. The channel halts when it encounters any bus error, and always raises its channel IRQ flag.
func (r *RegisterCh0ctrltrigType) GetAhberror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0ctrltrigFieldAhberrorMask) != 0
}

// RegisterCh0al1ctrlType Alias for channel 0 CTRL register
type RegisterCh0al1ctrlType uint32

func (r *RegisterCh0al1ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh0al1ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh0al1ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh0al1ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh0al1ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh0al1ctrlFieldCh0al1ctrlShift = 0
	RegisterCh0al1ctrlFieldCh0al1ctrlMask  = 0xffffffff
)

func (r *RegisterCh0al1ctrlType) GetCh0al1ctrl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh0al1ctrlFieldCh0al1ctrlMask) >> RegisterCh0al1ctrlFieldCh0al1ctrlShift)
}

func (r *RegisterCh0al1ctrlType) SetCh0al1ctrl(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh0al1ctrlFieldCh0al1ctrlMask)|(uint32(value)<<RegisterCh0al1ctrlFieldCh0al1ctrlShift))
}

// RegisterCh0al1readaddrType Alias for channel 0 READ_ADDR register
type RegisterCh0al1readaddrType uint32

func (r *RegisterCh0al1readaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh0al1readaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh0al1readaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh0al1readaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh0al1readaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh0al1readaddrFieldCh0al1readaddrShift = 0
	RegisterCh0al1readaddrFieldCh0al1readaddrMask  = 0xffffffff
)

func (r *RegisterCh0al1readaddrType) GetCh0al1readaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh0al1readaddrFieldCh0al1readaddrMask) >> RegisterCh0al1readaddrFieldCh0al1readaddrShift)
}

func (r *RegisterCh0al1readaddrType) SetCh0al1readaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh0al1readaddrFieldCh0al1readaddrMask)|(uint32(value)<<RegisterCh0al1readaddrFieldCh0al1readaddrShift))
}

// RegisterCh0al1writeaddrType Alias for channel 0 WRITE_ADDR register
type RegisterCh0al1writeaddrType uint32

func (r *RegisterCh0al1writeaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh0al1writeaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh0al1writeaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh0al1writeaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh0al1writeaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh0al1writeaddrFieldCh0al1writeaddrShift = 0
	RegisterCh0al1writeaddrFieldCh0al1writeaddrMask  = 0xffffffff
)

func (r *RegisterCh0al1writeaddrType) GetCh0al1writeaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh0al1writeaddrFieldCh0al1writeaddrMask) >> RegisterCh0al1writeaddrFieldCh0al1writeaddrShift)
}

func (r *RegisterCh0al1writeaddrType) SetCh0al1writeaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh0al1writeaddrFieldCh0al1writeaddrMask)|(uint32(value)<<RegisterCh0al1writeaddrFieldCh0al1writeaddrShift))
}

// RegisterCh0al1transcounttrigType Alias for channel 0 TRANS_COUNT register This is a trigger register (0xc). Writing a nonzero value will reload the channel counter and start the channel.
type RegisterCh0al1transcounttrigType uint32

func (r *RegisterCh0al1transcounttrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh0al1transcounttrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh0al1transcounttrigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh0al1transcounttrigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh0al1transcounttrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh0al1transcounttrigFieldCh0al1transcounttrigShift = 0
	RegisterCh0al1transcounttrigFieldCh0al1transcounttrigMask  = 0xffffffff
)

func (r *RegisterCh0al1transcounttrigType) GetCh0al1transcounttrig() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh0al1transcounttrigFieldCh0al1transcounttrigMask) >> RegisterCh0al1transcounttrigFieldCh0al1transcounttrigShift)
}

func (r *RegisterCh0al1transcounttrigType) SetCh0al1transcounttrig(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh0al1transcounttrigFieldCh0al1transcounttrigMask)|(uint32(value)<<RegisterCh0al1transcounttrigFieldCh0al1transcounttrigShift))
}

// RegisterCh0al2ctrlType Alias for channel 0 CTRL register
type RegisterCh0al2ctrlType uint32

func (r *RegisterCh0al2ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh0al2ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh0al2ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh0al2ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh0al2ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh0al2ctrlFieldCh0al2ctrlShift = 0
	RegisterCh0al2ctrlFieldCh0al2ctrlMask  = 0xffffffff
)

func (r *RegisterCh0al2ctrlType) GetCh0al2ctrl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh0al2ctrlFieldCh0al2ctrlMask) >> RegisterCh0al2ctrlFieldCh0al2ctrlShift)
}

func (r *RegisterCh0al2ctrlType) SetCh0al2ctrl(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh0al2ctrlFieldCh0al2ctrlMask)|(uint32(value)<<RegisterCh0al2ctrlFieldCh0al2ctrlShift))
}

// RegisterCh0al2transcountType Alias for channel 0 TRANS_COUNT register
type RegisterCh0al2transcountType uint32

func (r *RegisterCh0al2transcountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh0al2transcountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh0al2transcountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh0al2transcountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh0al2transcountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh0al2transcountFieldCh0al2transcountShift = 0
	RegisterCh0al2transcountFieldCh0al2transcountMask  = 0xffffffff
)

func (r *RegisterCh0al2transcountType) GetCh0al2transcount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh0al2transcountFieldCh0al2transcountMask) >> RegisterCh0al2transcountFieldCh0al2transcountShift)
}

func (r *RegisterCh0al2transcountType) SetCh0al2transcount(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh0al2transcountFieldCh0al2transcountMask)|(uint32(value)<<RegisterCh0al2transcountFieldCh0al2transcountShift))
}

// RegisterCh0al2readaddrType Alias for channel 0 READ_ADDR register
type RegisterCh0al2readaddrType uint32

func (r *RegisterCh0al2readaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh0al2readaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh0al2readaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh0al2readaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh0al2readaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh0al2readaddrFieldCh0al2readaddrShift = 0
	RegisterCh0al2readaddrFieldCh0al2readaddrMask  = 0xffffffff
)

func (r *RegisterCh0al2readaddrType) GetCh0al2readaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh0al2readaddrFieldCh0al2readaddrMask) >> RegisterCh0al2readaddrFieldCh0al2readaddrShift)
}

func (r *RegisterCh0al2readaddrType) SetCh0al2readaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh0al2readaddrFieldCh0al2readaddrMask)|(uint32(value)<<RegisterCh0al2readaddrFieldCh0al2readaddrShift))
}

// RegisterCh0al2writeaddrtrigType Alias for channel 0 WRITE_ADDR register This is a trigger register (0xc). Writing a nonzero value will reload the channel counter and start the channel.
type RegisterCh0al2writeaddrtrigType uint32

func (r *RegisterCh0al2writeaddrtrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh0al2writeaddrtrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh0al2writeaddrtrigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh0al2writeaddrtrigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh0al2writeaddrtrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh0al2writeaddrtrigFieldCh0al2writeaddrtrigShift = 0
	RegisterCh0al2writeaddrtrigFieldCh0al2writeaddrtrigMask  = 0xffffffff
)

func (r *RegisterCh0al2writeaddrtrigType) GetCh0al2writeaddrtrig() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh0al2writeaddrtrigFieldCh0al2writeaddrtrigMask) >> RegisterCh0al2writeaddrtrigFieldCh0al2writeaddrtrigShift)
}

func (r *RegisterCh0al2writeaddrtrigType) SetCh0al2writeaddrtrig(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh0al2writeaddrtrigFieldCh0al2writeaddrtrigMask)|(uint32(value)<<RegisterCh0al2writeaddrtrigFieldCh0al2writeaddrtrigShift))
}

// RegisterCh0al3ctrlType Alias for channel 0 CTRL register
type RegisterCh0al3ctrlType uint32

func (r *RegisterCh0al3ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh0al3ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh0al3ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh0al3ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh0al3ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh0al3ctrlFieldCh0al3ctrlShift = 0
	RegisterCh0al3ctrlFieldCh0al3ctrlMask  = 0xffffffff
)

func (r *RegisterCh0al3ctrlType) GetCh0al3ctrl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh0al3ctrlFieldCh0al3ctrlMask) >> RegisterCh0al3ctrlFieldCh0al3ctrlShift)
}

func (r *RegisterCh0al3ctrlType) SetCh0al3ctrl(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh0al3ctrlFieldCh0al3ctrlMask)|(uint32(value)<<RegisterCh0al3ctrlFieldCh0al3ctrlShift))
}

// RegisterCh0al3writeaddrType Alias for channel 0 WRITE_ADDR register
type RegisterCh0al3writeaddrType uint32

func (r *RegisterCh0al3writeaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh0al3writeaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh0al3writeaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh0al3writeaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh0al3writeaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh0al3writeaddrFieldCh0al3writeaddrShift = 0
	RegisterCh0al3writeaddrFieldCh0al3writeaddrMask  = 0xffffffff
)

func (r *RegisterCh0al3writeaddrType) GetCh0al3writeaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh0al3writeaddrFieldCh0al3writeaddrMask) >> RegisterCh0al3writeaddrFieldCh0al3writeaddrShift)
}

func (r *RegisterCh0al3writeaddrType) SetCh0al3writeaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh0al3writeaddrFieldCh0al3writeaddrMask)|(uint32(value)<<RegisterCh0al3writeaddrFieldCh0al3writeaddrShift))
}

// RegisterCh0al3transcountType Alias for channel 0 TRANS_COUNT register
type RegisterCh0al3transcountType uint32

func (r *RegisterCh0al3transcountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh0al3transcountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh0al3transcountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh0al3transcountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh0al3transcountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh0al3transcountFieldCh0al3transcountShift = 0
	RegisterCh0al3transcountFieldCh0al3transcountMask  = 0xffffffff
)

func (r *RegisterCh0al3transcountType) GetCh0al3transcount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh0al3transcountFieldCh0al3transcountMask) >> RegisterCh0al3transcountFieldCh0al3transcountShift)
}

func (r *RegisterCh0al3transcountType) SetCh0al3transcount(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh0al3transcountFieldCh0al3transcountMask)|(uint32(value)<<RegisterCh0al3transcountFieldCh0al3transcountShift))
}

// RegisterCh0al3readaddrtrigType Alias for channel 0 READ_ADDR register This is a trigger register (0xc). Writing a nonzero value will reload the channel counter and start the channel.
type RegisterCh0al3readaddrtrigType uint32

func (r *RegisterCh0al3readaddrtrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh0al3readaddrtrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh0al3readaddrtrigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh0al3readaddrtrigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh0al3readaddrtrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh0al3readaddrtrigFieldCh0al3readaddrtrigShift = 0
	RegisterCh0al3readaddrtrigFieldCh0al3readaddrtrigMask  = 0xffffffff
)

func (r *RegisterCh0al3readaddrtrigType) GetCh0al3readaddrtrig() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh0al3readaddrtrigFieldCh0al3readaddrtrigMask) >> RegisterCh0al3readaddrtrigFieldCh0al3readaddrtrigShift)
}

func (r *RegisterCh0al3readaddrtrigType) SetCh0al3readaddrtrig(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh0al3readaddrtrigFieldCh0al3readaddrtrigMask)|(uint32(value)<<RegisterCh0al3readaddrtrigFieldCh0al3readaddrtrigShift))
}

// RegisterCh1readaddrType DMA Channel 1 Read Address pointer
type RegisterCh1readaddrType uint32

func (r *RegisterCh1readaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh1readaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh1readaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh1readaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh1readaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh1readaddrFieldCh1readaddrShift = 0
	RegisterCh1readaddrFieldCh1readaddrMask  = 0xffffffff
)

// GetCh1readaddr This register updates automatically each time a read completes. The current value is the next address to be read by this channel.
func (r *RegisterCh1readaddrType) GetCh1readaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh1readaddrFieldCh1readaddrMask) >> RegisterCh1readaddrFieldCh1readaddrShift)
}

// SetCh1readaddr This register updates automatically each time a read completes. The current value is the next address to be read by this channel.
func (r *RegisterCh1readaddrType) SetCh1readaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh1readaddrFieldCh1readaddrMask)|(uint32(value)<<RegisterCh1readaddrFieldCh1readaddrShift))
}

// RegisterCh1writeaddrType DMA Channel 1 Write Address pointer
type RegisterCh1writeaddrType uint32

func (r *RegisterCh1writeaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh1writeaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh1writeaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh1writeaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh1writeaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh1writeaddrFieldCh1writeaddrShift = 0
	RegisterCh1writeaddrFieldCh1writeaddrMask  = 0xffffffff
)

// GetCh1writeaddr This register updates automatically each time a write completes. The current value is the next address to be written by this channel.
func (r *RegisterCh1writeaddrType) GetCh1writeaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh1writeaddrFieldCh1writeaddrMask) >> RegisterCh1writeaddrFieldCh1writeaddrShift)
}

// SetCh1writeaddr This register updates automatically each time a write completes. The current value is the next address to be written by this channel.
func (r *RegisterCh1writeaddrType) SetCh1writeaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh1writeaddrFieldCh1writeaddrMask)|(uint32(value)<<RegisterCh1writeaddrFieldCh1writeaddrShift))
}

// RegisterCh1transcountType DMA Channel 1 Transfer Count
type RegisterCh1transcountType uint32

func (r *RegisterCh1transcountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh1transcountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh1transcountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh1transcountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh1transcountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh1transcountFieldCh1transcountShift = 0
	RegisterCh1transcountFieldCh1transcountMask  = 0xffffffff
)

// GetCh1transcount Program the number of bus transfers a channel will perform before halting. Note that, if transfers are larger than one byte in size, this is not equal to the number of bytes transferred (see CTRL_DATA_SIZE). When the channel is active, reading this register shows the number of transfers remaining, updating automatically each time a write transfer completes. Writing this register sets the RELOAD value for the transfer counter. Each time this channel is triggered, the RELOAD value is copied into the live transfer counter. The channel can be started multiple times, and will perform the same number of transfers each time, as programmed by most recent write. The RELOAD value can be observed at CHx_DBG_TCR. If TRANS_COUNT is used as a trigger, the written value is used immediately as the length of the new transfer sequence, as well as being written to RELOAD.
func (r *RegisterCh1transcountType) GetCh1transcount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh1transcountFieldCh1transcountMask) >> RegisterCh1transcountFieldCh1transcountShift)
}

// SetCh1transcount Program the number of bus transfers a channel will perform before halting. Note that, if transfers are larger than one byte in size, this is not equal to the number of bytes transferred (see CTRL_DATA_SIZE). When the channel is active, reading this register shows the number of transfers remaining, updating automatically each time a write transfer completes. Writing this register sets the RELOAD value for the transfer counter. Each time this channel is triggered, the RELOAD value is copied into the live transfer counter. The channel can be started multiple times, and will perform the same number of transfers each time, as programmed by most recent write. The RELOAD value can be observed at CHx_DBG_TCR. If TRANS_COUNT is used as a trigger, the written value is used immediately as the length of the new transfer sequence, as well as being written to RELOAD.
func (r *RegisterCh1transcountType) SetCh1transcount(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh1transcountFieldCh1transcountMask)|(uint32(value)<<RegisterCh1transcountFieldCh1transcountShift))
}

// RegisterCh1ctrltrigType DMA Channel 1 Control and Status
type RegisterCh1ctrltrigType uint32

func (r *RegisterCh1ctrltrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh1ctrltrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCh1ctrltrigType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCh1ctrltrigType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)&^mask)
}

func (r *RegisterCh1ctrltrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh1ctrltrigFieldEnShift = 0
	RegisterCh1ctrltrigFieldEnMask  = 0x1
)

// GetEn DMA Channel Enable. When 1, the channel will respond to triggering events, which will cause it to become BUSY and start transferring data. When 0, the channel will ignore triggers, stop issuing transfers, and pause the current transfer sequence (i.e. BUSY will remain high if already high)
func (r *RegisterCh1ctrltrigType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1ctrltrigFieldEnMask) != 0
}

// SetEn DMA Channel Enable. When 1, the channel will respond to triggering events, which will cause it to become BUSY and start transferring data. When 0, the channel will ignore triggers, stop issuing transfers, and pause the current transfer sequence (i.e. BUSY will remain high if already high)
func (r *RegisterCh1ctrltrigType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffe)|RegisterCh1ctrltrigFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffe)&^RegisterCh1ctrltrigFieldEnMask)
	}
}

const (
	RegisterCh1ctrltrigFieldHighpriorityShift = 1
	RegisterCh1ctrltrigFieldHighpriorityMask  = 0x2
)

// GetHighpriority HIGH_PRIORITY gives a channel preferential treatment in issue scheduling: in each scheduling round, all high priority channels are considered first, and then only a single low priority channel, before returning to the high priority channels. This only affects the order in which the DMA schedules channels. The DMA's bus priority is not changed. If the DMA is not saturated then a low priority channel will see no loss of throughput.
func (r *RegisterCh1ctrltrigType) GetHighpriority() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1ctrltrigFieldHighpriorityMask) != 0
}

// SetHighpriority HIGH_PRIORITY gives a channel preferential treatment in issue scheduling: in each scheduling round, all high priority channels are considered first, and then only a single low priority channel, before returning to the high priority channels. This only affects the order in which the DMA schedules channels. The DMA's bus priority is not changed. If the DMA is not saturated then a low priority channel will see no loss of throughput.
func (r *RegisterCh1ctrltrigType) SetHighpriority(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffd)|RegisterCh1ctrltrigFieldHighpriorityMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffd)&^RegisterCh1ctrltrigFieldHighpriorityMask)
	}
}

type RegisterCh1ctrltrigFieldData_sizeEnumType uint8

const (
	RegisterCh1ctrltrigFieldDatasizeEnumSize_byte     RegisterCh1ctrltrigFieldData_sizeEnumType = 0x0
	RegisterCh1ctrltrigFieldDatasizeEnumSize_halfword RegisterCh1ctrltrigFieldData_sizeEnumType = 0x1
	RegisterCh1ctrltrigFieldDatasizeEnumSize_word     RegisterCh1ctrltrigFieldData_sizeEnumType = 0x2

	RegisterCh1ctrltrigFieldDatasizeShift = 2
	RegisterCh1ctrltrigFieldDatasizeMask  = 0xc
)

// GetDatasize Set the size of each bus transfer (byte/halfword/word). READ_ADDR and WRITE_ADDR advance by this amount (1/2/4 bytes) with each transfer.
func (r *RegisterCh1ctrltrigType) GetDatasize() RegisterCh1ctrltrigFieldData_sizeEnumType {
	return RegisterCh1ctrltrigFieldData_sizeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh1ctrltrigFieldDatasizeMask) >> RegisterCh1ctrltrigFieldDatasizeShift)
}

// SetDatasize Set the size of each bus transfer (byte/halfword/word). READ_ADDR and WRITE_ADDR advance by this amount (1/2/4 bytes) with each transfer.
func (r *RegisterCh1ctrltrigType) SetDatasize(value RegisterCh1ctrltrigFieldData_sizeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffff3)|(uint32(value)<<RegisterCh1ctrltrigFieldDatasizeShift))
}

const (
	RegisterCh1ctrltrigFieldIncrreadShift = 4
	RegisterCh1ctrltrigFieldIncrreadMask  = 0x10
)

// GetIncrread If 1, the read address increments with each transfer. If 0, each read is directed to the same, initial address. Generally this should be disabled for peripheral-to-memory transfers.
func (r *RegisterCh1ctrltrigType) GetIncrread() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1ctrltrigFieldIncrreadMask) != 0
}

// SetIncrread If 1, the read address increments with each transfer. If 0, each read is directed to the same, initial address. Generally this should be disabled for peripheral-to-memory transfers.
func (r *RegisterCh1ctrltrigType) SetIncrread(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffef)|RegisterCh1ctrltrigFieldIncrreadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffef)&^RegisterCh1ctrltrigFieldIncrreadMask)
	}
}

const (
	RegisterCh1ctrltrigFieldIncrwriteShift = 5
	RegisterCh1ctrltrigFieldIncrwriteMask  = 0x20
)

// GetIncrwrite If 1, the write address increments with each transfer. If 0, each write is directed to the same, initial address. Generally this should be disabled for memory-to-peripheral transfers.
func (r *RegisterCh1ctrltrigType) GetIncrwrite() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1ctrltrigFieldIncrwriteMask) != 0
}

// SetIncrwrite If 1, the write address increments with each transfer. If 0, each write is directed to the same, initial address. Generally this should be disabled for memory-to-peripheral transfers.
func (r *RegisterCh1ctrltrigType) SetIncrwrite(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffdf)|RegisterCh1ctrltrigFieldIncrwriteMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffdf)&^RegisterCh1ctrltrigFieldIncrwriteMask)
	}
}

type RegisterCh1ctrltrigFieldRing_sizeEnumType uint8

const (
	RegisterCh1ctrltrigFieldRingsizeEnumRing_none RegisterCh1ctrltrigFieldRing_sizeEnumType = 0x0

	RegisterCh1ctrltrigFieldRingsizeShift = 6
	RegisterCh1ctrltrigFieldRingsizeMask  = 0x3c0
)

// GetRingsize Size of address wrap region. If 0, don't wrap. For values n > 0, only the lower n bits of the address will change. This wraps the address on a (1 << n) byte boundary, facilitating access to naturally-aligned ring buffers. Ring sizes between 2 and 32768 bytes are possible. This can apply to either read or write addresses, based on value of RING_SEL.
func (r *RegisterCh1ctrltrigType) GetRingsize() RegisterCh1ctrltrigFieldRing_sizeEnumType {
	return RegisterCh1ctrltrigFieldRing_sizeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh1ctrltrigFieldRingsizeMask) >> RegisterCh1ctrltrigFieldRingsizeShift)
}

// SetRingsize Size of address wrap region. If 0, don't wrap. For values n > 0, only the lower n bits of the address will change. This wraps the address on a (1 << n) byte boundary, facilitating access to naturally-aligned ring buffers. Ring sizes between 2 and 32768 bytes are possible. This can apply to either read or write addresses, based on value of RING_SEL.
func (r *RegisterCh1ctrltrigType) SetRingsize(value RegisterCh1ctrltrigFieldRing_sizeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffc3f)|(uint32(value)<<RegisterCh1ctrltrigFieldRingsizeShift))
}

const (
	RegisterCh1ctrltrigFieldRingselShift = 10
	RegisterCh1ctrltrigFieldRingselMask  = 0x400
)

// GetRingsel Select whether RING_SIZE applies to read or write addresses. If 0, read addresses are wrapped on a (1 << RING_SIZE) boundary. If 1, write addresses are wrapped.
func (r *RegisterCh1ctrltrigType) GetRingsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1ctrltrigFieldRingselMask) != 0
}

// SetRingsel Select whether RING_SIZE applies to read or write addresses. If 0, read addresses are wrapped on a (1 << RING_SIZE) boundary. If 1, write addresses are wrapped.
func (r *RegisterCh1ctrltrigType) SetRingsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffbff)|RegisterCh1ctrltrigFieldRingselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffbff)&^RegisterCh1ctrltrigFieldRingselMask)
	}
}

const (
	RegisterCh1ctrltrigFieldChaintoShift = 11
	RegisterCh1ctrltrigFieldChaintoMask  = 0x7800
)

// GetChainto When this channel completes, it will trigger the channel indicated by CHAIN_TO. Disable by setting CHAIN_TO = _(this channel)_.
func (r *RegisterCh1ctrltrigType) GetChainto() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh1ctrltrigFieldChaintoMask) >> RegisterCh1ctrltrigFieldChaintoShift)
}

// SetChainto When this channel completes, it will trigger the channel indicated by CHAIN_TO. Disable by setting CHAIN_TO = _(this channel)_.
func (r *RegisterCh1ctrltrigType) SetChainto(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xff87ff)|(uint32(value)<<RegisterCh1ctrltrigFieldChaintoShift))
}

type RegisterCh1ctrltrigFieldTreq_selEnumType uint8

const (
	// RegisterCh1ctrltrigFieldTreqselEnumPio0_tx0 Select PIO0's TX FIFO 0 as TREQ
	RegisterCh1ctrltrigFieldTreqselEnumPio0_tx0 RegisterCh1ctrltrigFieldTreq_selEnumType = 0x0

	// RegisterCh1ctrltrigFieldTreqselEnumPio0_tx1 Select PIO0's TX FIFO 1 as TREQ
	RegisterCh1ctrltrigFieldTreqselEnumPio0_tx1 RegisterCh1ctrltrigFieldTreq_selEnumType = 0x1

	// RegisterCh1ctrltrigFieldTreqselEnumPio0_tx2 Select PIO0's TX FIFO 2 as TREQ
	RegisterCh1ctrltrigFieldTreqselEnumPio0_tx2 RegisterCh1ctrltrigFieldTreq_selEnumType = 0x2

	// RegisterCh1ctrltrigFieldTreqselEnumPio0_tx3 Select PIO0's TX FIFO 3 as TREQ
	RegisterCh1ctrltrigFieldTreqselEnumPio0_tx3 RegisterCh1ctrltrigFieldTreq_selEnumType = 0x3

	// RegisterCh1ctrltrigFieldTreqselEnumPio0_rx0 Select PIO0's RX FIFO 0 as TREQ
	RegisterCh1ctrltrigFieldTreqselEnumPio0_rx0 RegisterCh1ctrltrigFieldTreq_selEnumType = 0x4

	// RegisterCh1ctrltrigFieldTreqselEnumPio0_rx1 Select PIO0's RX FIFO 1 as TREQ
	RegisterCh1ctrltrigFieldTreqselEnumPio0_rx1 RegisterCh1ctrltrigFieldTreq_selEnumType = 0x5

	// RegisterCh1ctrltrigFieldTreqselEnumPio0_rx2 Select PIO0's RX FIFO 2 as TREQ
	RegisterCh1ctrltrigFieldTreqselEnumPio0_rx2 RegisterCh1ctrltrigFieldTreq_selEnumType = 0x6

	// RegisterCh1ctrltrigFieldTreqselEnumPio0_rx3 Select PIO0's RX FIFO 3 as TREQ
	RegisterCh1ctrltrigFieldTreqselEnumPio0_rx3 RegisterCh1ctrltrigFieldTreq_selEnumType = 0x7

	// RegisterCh1ctrltrigFieldTreqselEnumPio1_tx0 Select PIO1's TX FIFO 0 as TREQ
	RegisterCh1ctrltrigFieldTreqselEnumPio1_tx0 RegisterCh1ctrltrigFieldTreq_selEnumType = 0x8

	// RegisterCh1ctrltrigFieldTreqselEnumPio1_tx1 Select PIO1's TX FIFO 1 as TREQ
	RegisterCh1ctrltrigFieldTreqselEnumPio1_tx1 RegisterCh1ctrltrigFieldTreq_selEnumType = 0x9

	// RegisterCh1ctrltrigFieldTreqselEnumPio1_tx2 Select PIO1's TX FIFO 2 as TREQ
	RegisterCh1ctrltrigFieldTreqselEnumPio1_tx2 RegisterCh1ctrltrigFieldTreq_selEnumType = 0xa

	// RegisterCh1ctrltrigFieldTreqselEnumPio1_tx3 Select PIO1's TX FIFO 3 as TREQ
	RegisterCh1ctrltrigFieldTreqselEnumPio1_tx3 RegisterCh1ctrltrigFieldTreq_selEnumType = 0xb

	// RegisterCh1ctrltrigFieldTreqselEnumPio1_rx0 Select PIO1's RX FIFO 0 as TREQ
	RegisterCh1ctrltrigFieldTreqselEnumPio1_rx0 RegisterCh1ctrltrigFieldTreq_selEnumType = 0xc

	// RegisterCh1ctrltrigFieldTreqselEnumPio1_rx1 Select PIO1's RX FIFO 1 as TREQ
	RegisterCh1ctrltrigFieldTreqselEnumPio1_rx1 RegisterCh1ctrltrigFieldTreq_selEnumType = 0xd

	// RegisterCh1ctrltrigFieldTreqselEnumPio1_rx2 Select PIO1's RX FIFO 2 as TREQ
	RegisterCh1ctrltrigFieldTreqselEnumPio1_rx2 RegisterCh1ctrltrigFieldTreq_selEnumType = 0xe

	// RegisterCh1ctrltrigFieldTreqselEnumPio1_rx3 Select PIO1's RX FIFO 3 as TREQ
	RegisterCh1ctrltrigFieldTreqselEnumPio1_rx3 RegisterCh1ctrltrigFieldTreq_selEnumType = 0xf

	// RegisterCh1ctrltrigFieldTreqselEnumSpi0_tx Select SPI0's TX FIFO as TREQ
	RegisterCh1ctrltrigFieldTreqselEnumSpi0_tx RegisterCh1ctrltrigFieldTreq_selEnumType = 0x10

	// RegisterCh1ctrltrigFieldTreqselEnumSpi0_rx Select SPI0's RX FIFO as TREQ
	RegisterCh1ctrltrigFieldTreqselEnumSpi0_rx RegisterCh1ctrltrigFieldTreq_selEnumType = 0x11

	// RegisterCh1ctrltrigFieldTreqselEnumSpi1_tx Select SPI1's TX FIFO as TREQ
	RegisterCh1ctrltrigFieldTreqselEnumSpi1_tx RegisterCh1ctrltrigFieldTreq_selEnumType = 0x12

	// RegisterCh1ctrltrigFieldTreqselEnumSpi1_rx Select SPI1's RX FIFO as TREQ
	RegisterCh1ctrltrigFieldTreqselEnumSpi1_rx RegisterCh1ctrltrigFieldTreq_selEnumType = 0x13

	// RegisterCh1ctrltrigFieldTreqselEnumUart0_tx Select UART0's TX FIFO as TREQ
	RegisterCh1ctrltrigFieldTreqselEnumUart0_tx RegisterCh1ctrltrigFieldTreq_selEnumType = 0x14

	// RegisterCh1ctrltrigFieldTreqselEnumUart0_rx Select UART0's RX FIFO as TREQ
	RegisterCh1ctrltrigFieldTreqselEnumUart0_rx RegisterCh1ctrltrigFieldTreq_selEnumType = 0x15

	// RegisterCh1ctrltrigFieldTreqselEnumUart1_tx Select UART1's TX FIFO as TREQ
	RegisterCh1ctrltrigFieldTreqselEnumUart1_tx RegisterCh1ctrltrigFieldTreq_selEnumType = 0x16

	// RegisterCh1ctrltrigFieldTreqselEnumUart1_rx Select UART1's RX FIFO as TREQ
	RegisterCh1ctrltrigFieldTreqselEnumUart1_rx RegisterCh1ctrltrigFieldTreq_selEnumType = 0x17

	// RegisterCh1ctrltrigFieldTreqselEnumPwm_wrap0 Select PWM Counter 0's Wrap Value as TREQ
	RegisterCh1ctrltrigFieldTreqselEnumPwm_wrap0 RegisterCh1ctrltrigFieldTreq_selEnumType = 0x18

	// RegisterCh1ctrltrigFieldTreqselEnumPwm_wrap1 Select PWM Counter 1's Wrap Value as TREQ
	RegisterCh1ctrltrigFieldTreqselEnumPwm_wrap1 RegisterCh1ctrltrigFieldTreq_selEnumType = 0x19

	// RegisterCh1ctrltrigFieldTreqselEnumPwm_wrap2 Select PWM Counter 2's Wrap Value as TREQ
	RegisterCh1ctrltrigFieldTreqselEnumPwm_wrap2 RegisterCh1ctrltrigFieldTreq_selEnumType = 0x1a

	// RegisterCh1ctrltrigFieldTreqselEnumPwm_wrap3 Select PWM Counter 3's Wrap Value as TREQ
	RegisterCh1ctrltrigFieldTreqselEnumPwm_wrap3 RegisterCh1ctrltrigFieldTreq_selEnumType = 0x1b

	// RegisterCh1ctrltrigFieldTreqselEnumPwm_wrap4 Select PWM Counter 4's Wrap Value as TREQ
	RegisterCh1ctrltrigFieldTreqselEnumPwm_wrap4 RegisterCh1ctrltrigFieldTreq_selEnumType = 0x1c

	// RegisterCh1ctrltrigFieldTreqselEnumPwm_wrap5 Select PWM Counter 5's Wrap Value as TREQ
	RegisterCh1ctrltrigFieldTreqselEnumPwm_wrap5 RegisterCh1ctrltrigFieldTreq_selEnumType = 0x1d

	// RegisterCh1ctrltrigFieldTreqselEnumPwm_wrap6 Select PWM Counter 6's Wrap Value as TREQ
	RegisterCh1ctrltrigFieldTreqselEnumPwm_wrap6 RegisterCh1ctrltrigFieldTreq_selEnumType = 0x1e

	// RegisterCh1ctrltrigFieldTreqselEnumPwm_wrap7 Select PWM Counter 7's Wrap Value as TREQ
	RegisterCh1ctrltrigFieldTreqselEnumPwm_wrap7 RegisterCh1ctrltrigFieldTreq_selEnumType = 0x1f

	// RegisterCh1ctrltrigFieldTreqselEnumI2c0_tx Select I2C0's TX FIFO as TREQ
	RegisterCh1ctrltrigFieldTreqselEnumI2c0_tx RegisterCh1ctrltrigFieldTreq_selEnumType = 0x20

	// RegisterCh1ctrltrigFieldTreqselEnumI2c0_rx Select I2C0's RX FIFO as TREQ
	RegisterCh1ctrltrigFieldTreqselEnumI2c0_rx RegisterCh1ctrltrigFieldTreq_selEnumType = 0x21

	// RegisterCh1ctrltrigFieldTreqselEnumI2c1_tx Select I2C1's TX FIFO as TREQ
	RegisterCh1ctrltrigFieldTreqselEnumI2c1_tx RegisterCh1ctrltrigFieldTreq_selEnumType = 0x22

	// RegisterCh1ctrltrigFieldTreqselEnumI2c1_rx Select I2C1's RX FIFO as TREQ
	RegisterCh1ctrltrigFieldTreqselEnumI2c1_rx RegisterCh1ctrltrigFieldTreq_selEnumType = 0x23

	// RegisterCh1ctrltrigFieldTreqselEnumAdc Select the ADC as TREQ
	RegisterCh1ctrltrigFieldTreqselEnumAdc RegisterCh1ctrltrigFieldTreq_selEnumType = 0x24

	// RegisterCh1ctrltrigFieldTreqselEnumXip_stream Select the XIP Streaming FIFO as TREQ
	RegisterCh1ctrltrigFieldTreqselEnumXip_stream RegisterCh1ctrltrigFieldTreq_selEnumType = 0x25

	// RegisterCh1ctrltrigFieldTreqselEnumXip_ssitx Select the XIP SSI TX FIFO as TREQ
	RegisterCh1ctrltrigFieldTreqselEnumXip_ssitx RegisterCh1ctrltrigFieldTreq_selEnumType = 0x26

	// RegisterCh1ctrltrigFieldTreqselEnumXip_ssirx Select the XIP SSI RX FIFO as TREQ
	RegisterCh1ctrltrigFieldTreqselEnumXip_ssirx RegisterCh1ctrltrigFieldTreq_selEnumType = 0x27

	// RegisterCh1ctrltrigFieldTreqselEnumTimer0 Select Timer 0 as TREQ
	RegisterCh1ctrltrigFieldTreqselEnumTimer0 RegisterCh1ctrltrigFieldTreq_selEnumType = 0x3b

	// RegisterCh1ctrltrigFieldTreqselEnumTimer1 Select Timer 1 as TREQ
	RegisterCh1ctrltrigFieldTreqselEnumTimer1 RegisterCh1ctrltrigFieldTreq_selEnumType = 0x3c

	// RegisterCh1ctrltrigFieldTreqselEnumTimer2 Select Timer 2 as TREQ (Optional)
	RegisterCh1ctrltrigFieldTreqselEnumTimer2 RegisterCh1ctrltrigFieldTreq_selEnumType = 0x3d

	// RegisterCh1ctrltrigFieldTreqselEnumTimer3 Select Timer 3 as TREQ (Optional)
	RegisterCh1ctrltrigFieldTreqselEnumTimer3 RegisterCh1ctrltrigFieldTreq_selEnumType = 0x3e

	// RegisterCh1ctrltrigFieldTreqselEnumPermanent Permanent request, for unpaced transfers.
	RegisterCh1ctrltrigFieldTreqselEnumPermanent RegisterCh1ctrltrigFieldTreq_selEnumType = 0x3f

	RegisterCh1ctrltrigFieldTreqselShift = 15
	RegisterCh1ctrltrigFieldTreqselMask  = 0x1f8000
)

// GetTreqsel Select a Transfer Request signal. The channel uses the transfer request signal to pace its data transfer rate. Sources for TREQ signals are internal (TIMERS) or external (DREQ, a Data Request from the system). 0x0 to 0x3a -> select DREQ n as TREQ
func (r *RegisterCh1ctrltrigType) GetTreqsel() RegisterCh1ctrltrigFieldTreq_selEnumType {
	return RegisterCh1ctrltrigFieldTreq_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh1ctrltrigFieldTreqselMask) >> RegisterCh1ctrltrigFieldTreqselShift)
}

// SetTreqsel Select a Transfer Request signal. The channel uses the transfer request signal to pace its data transfer rate. Sources for TREQ signals are internal (TIMERS) or external (DREQ, a Data Request from the system). 0x0 to 0x3a -> select DREQ n as TREQ
func (r *RegisterCh1ctrltrigType) SetTreqsel(value RegisterCh1ctrltrigFieldTreq_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xe07fff)|(uint32(value)<<RegisterCh1ctrltrigFieldTreqselShift))
}

const (
	RegisterCh1ctrltrigFieldIrqquietShift = 21
	RegisterCh1ctrltrigFieldIrqquietMask  = 0x200000
)

// GetIrqquiet In QUIET mode, the channel does not generate IRQs at the end of every transfer block. Instead, an IRQ is raised when NULL is written to a trigger register, indicating the end of a control block chain. This reduces the number of interrupts to be serviced by the CPU when transferring a DMA chain of many small control blocks.
func (r *RegisterCh1ctrltrigType) GetIrqquiet() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1ctrltrigFieldIrqquietMask) != 0
}

// SetIrqquiet In QUIET mode, the channel does not generate IRQs at the end of every transfer block. Instead, an IRQ is raised when NULL is written to a trigger register, indicating the end of a control block chain. This reduces the number of interrupts to be serviced by the CPU when transferring a DMA chain of many small control blocks.
func (r *RegisterCh1ctrltrigType) SetIrqquiet(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdfffff)|RegisterCh1ctrltrigFieldIrqquietMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdfffff)&^RegisterCh1ctrltrigFieldIrqquietMask)
	}
}

const (
	RegisterCh1ctrltrigFieldBswapShift = 22
	RegisterCh1ctrltrigFieldBswapMask  = 0x400000
)

// GetBswap Apply byte-swap transformation to DMA data. For byte data, this has no effect. For halfword data, the two bytes of each halfword are swapped. For word data, the four bytes of each word are swapped to reverse order.
func (r *RegisterCh1ctrltrigType) GetBswap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1ctrltrigFieldBswapMask) != 0
}

// SetBswap Apply byte-swap transformation to DMA data. For byte data, this has no effect. For halfword data, the two bytes of each halfword are swapped. For word data, the four bytes of each word are swapped to reverse order.
func (r *RegisterCh1ctrltrigType) SetBswap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbfffff)|RegisterCh1ctrltrigFieldBswapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbfffff)&^RegisterCh1ctrltrigFieldBswapMask)
	}
}

const (
	RegisterCh1ctrltrigFieldSniffenShift = 23
	RegisterCh1ctrltrigFieldSniffenMask  = 0x800000
)

// GetSniffen If 1, this channel's data transfers are visible to the sniff hardware, and each transfer will advance the state of the checksum. This only applies if the sniff hardware is enabled, and has this channel selected. This allows checksum to be enabled or disabled on a per-control- block basis.
func (r *RegisterCh1ctrltrigType) GetSniffen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1ctrltrigFieldSniffenMask) != 0
}

// SetSniffen If 1, this channel's data transfers are visible to the sniff hardware, and each transfer will advance the state of the checksum. This only applies if the sniff hardware is enabled, and has this channel selected. This allows checksum to be enabled or disabled on a per-control- block basis.
func (r *RegisterCh1ctrltrigType) SetSniffen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fffff)|RegisterCh1ctrltrigFieldSniffenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fffff)&^RegisterCh1ctrltrigFieldSniffenMask)
	}
}

const (
	RegisterCh1ctrltrigFieldBusyShift = 24
	RegisterCh1ctrltrigFieldBusyMask  = 0x1000000
)

// GetBusy This flag goes high when the channel starts a new transfer sequence, and low when the last transfer of that sequence completes. Clearing EN while BUSY is high pauses the channel, and BUSY will stay high while paused. To terminate a sequence early (and clear the BUSY flag), see CHAN_ABORT.
func (r *RegisterCh1ctrltrigType) GetBusy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1ctrltrigFieldBusyMask) != 0
}

const (
	RegisterCh1ctrltrigFieldWriteerrorShift = 29
	RegisterCh1ctrltrigFieldWriteerrorMask  = 0x20000000
)

// GetWriteerror If 1, the channel received a write bus error. Write one to clear. WRITE_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 5 transfers later)
func (r *RegisterCh1ctrltrigType) GetWriteerror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1ctrltrigFieldWriteerrorMask) != 0
}

// ClearWriteerror If 1, the channel received a write bus error. Write one to clear. WRITE_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 5 transfers later)
//
// ClearWriteerror clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCh1ctrltrigType) ClearWriteerror() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)|RegisterCh1ctrltrigFieldWriteerrorMask)
}

const (
	RegisterCh1ctrltrigFieldReaderrorShift = 30
	RegisterCh1ctrltrigFieldReaderrorMask  = 0x40000000
)

// GetReaderror If 1, the channel received a read bus error. Write one to clear. READ_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 3 transfers later)
func (r *RegisterCh1ctrltrigType) GetReaderror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1ctrltrigFieldReaderrorMask) != 0
}

// ClearReaderror If 1, the channel received a read bus error. Write one to clear. READ_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 3 transfers later)
//
// ClearReaderror clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCh1ctrltrigType) ClearReaderror() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)|RegisterCh1ctrltrigFieldReaderrorMask)
}

const (
	RegisterCh1ctrltrigFieldAhberrorShift = 31
	RegisterCh1ctrltrigFieldAhberrorMask  = 0x80000000
)

// GetAhberror Logical OR of the READ_ERROR and WRITE_ERROR flags. The channel halts when it encounters any bus error, and always raises its channel IRQ flag.
func (r *RegisterCh1ctrltrigType) GetAhberror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1ctrltrigFieldAhberrorMask) != 0
}

// RegisterCh1al1ctrlType Alias for channel 1 CTRL register
type RegisterCh1al1ctrlType uint32

func (r *RegisterCh1al1ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh1al1ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh1al1ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh1al1ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh1al1ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh1al1ctrlFieldCh1al1ctrlShift = 0
	RegisterCh1al1ctrlFieldCh1al1ctrlMask  = 0xffffffff
)

func (r *RegisterCh1al1ctrlType) GetCh1al1ctrl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh1al1ctrlFieldCh1al1ctrlMask) >> RegisterCh1al1ctrlFieldCh1al1ctrlShift)
}

func (r *RegisterCh1al1ctrlType) SetCh1al1ctrl(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh1al1ctrlFieldCh1al1ctrlMask)|(uint32(value)<<RegisterCh1al1ctrlFieldCh1al1ctrlShift))
}

// RegisterCh1al1readaddrType Alias for channel 1 READ_ADDR register
type RegisterCh1al1readaddrType uint32

func (r *RegisterCh1al1readaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh1al1readaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh1al1readaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh1al1readaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh1al1readaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh1al1readaddrFieldCh1al1readaddrShift = 0
	RegisterCh1al1readaddrFieldCh1al1readaddrMask  = 0xffffffff
)

func (r *RegisterCh1al1readaddrType) GetCh1al1readaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh1al1readaddrFieldCh1al1readaddrMask) >> RegisterCh1al1readaddrFieldCh1al1readaddrShift)
}

func (r *RegisterCh1al1readaddrType) SetCh1al1readaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh1al1readaddrFieldCh1al1readaddrMask)|(uint32(value)<<RegisterCh1al1readaddrFieldCh1al1readaddrShift))
}

// RegisterCh1al1writeaddrType Alias for channel 1 WRITE_ADDR register
type RegisterCh1al1writeaddrType uint32

func (r *RegisterCh1al1writeaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh1al1writeaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh1al1writeaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh1al1writeaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh1al1writeaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh1al1writeaddrFieldCh1al1writeaddrShift = 0
	RegisterCh1al1writeaddrFieldCh1al1writeaddrMask  = 0xffffffff
)

func (r *RegisterCh1al1writeaddrType) GetCh1al1writeaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh1al1writeaddrFieldCh1al1writeaddrMask) >> RegisterCh1al1writeaddrFieldCh1al1writeaddrShift)
}

func (r *RegisterCh1al1writeaddrType) SetCh1al1writeaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh1al1writeaddrFieldCh1al1writeaddrMask)|(uint32(value)<<RegisterCh1al1writeaddrFieldCh1al1writeaddrShift))
}

// RegisterCh1al1transcounttrigType Alias for channel 1 TRANS_COUNT register This is a trigger register (0xc). Writing a nonzero value will reload the channel counter and start the channel.
type RegisterCh1al1transcounttrigType uint32

func (r *RegisterCh1al1transcounttrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh1al1transcounttrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh1al1transcounttrigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh1al1transcounttrigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh1al1transcounttrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh1al1transcounttrigFieldCh1al1transcounttrigShift = 0
	RegisterCh1al1transcounttrigFieldCh1al1transcounttrigMask  = 0xffffffff
)

func (r *RegisterCh1al1transcounttrigType) GetCh1al1transcounttrig() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh1al1transcounttrigFieldCh1al1transcounttrigMask) >> RegisterCh1al1transcounttrigFieldCh1al1transcounttrigShift)
}

func (r *RegisterCh1al1transcounttrigType) SetCh1al1transcounttrig(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh1al1transcounttrigFieldCh1al1transcounttrigMask)|(uint32(value)<<RegisterCh1al1transcounttrigFieldCh1al1transcounttrigShift))
}

// RegisterCh1al2ctrlType Alias for channel 1 CTRL register
type RegisterCh1al2ctrlType uint32

func (r *RegisterCh1al2ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh1al2ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh1al2ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh1al2ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh1al2ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh1al2ctrlFieldCh1al2ctrlShift = 0
	RegisterCh1al2ctrlFieldCh1al2ctrlMask  = 0xffffffff
)

func (r *RegisterCh1al2ctrlType) GetCh1al2ctrl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh1al2ctrlFieldCh1al2ctrlMask) >> RegisterCh1al2ctrlFieldCh1al2ctrlShift)
}

func (r *RegisterCh1al2ctrlType) SetCh1al2ctrl(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh1al2ctrlFieldCh1al2ctrlMask)|(uint32(value)<<RegisterCh1al2ctrlFieldCh1al2ctrlShift))
}

// RegisterCh1al2transcountType Alias for channel 1 TRANS_COUNT register
type RegisterCh1al2transcountType uint32

func (r *RegisterCh1al2transcountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh1al2transcountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh1al2transcountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh1al2transcountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh1al2transcountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh1al2transcountFieldCh1al2transcountShift = 0
	RegisterCh1al2transcountFieldCh1al2transcountMask  = 0xffffffff
)

func (r *RegisterCh1al2transcountType) GetCh1al2transcount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh1al2transcountFieldCh1al2transcountMask) >> RegisterCh1al2transcountFieldCh1al2transcountShift)
}

func (r *RegisterCh1al2transcountType) SetCh1al2transcount(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh1al2transcountFieldCh1al2transcountMask)|(uint32(value)<<RegisterCh1al2transcountFieldCh1al2transcountShift))
}

// RegisterCh1al2readaddrType Alias for channel 1 READ_ADDR register
type RegisterCh1al2readaddrType uint32

func (r *RegisterCh1al2readaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh1al2readaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh1al2readaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh1al2readaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh1al2readaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh1al2readaddrFieldCh1al2readaddrShift = 0
	RegisterCh1al2readaddrFieldCh1al2readaddrMask  = 0xffffffff
)

func (r *RegisterCh1al2readaddrType) GetCh1al2readaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh1al2readaddrFieldCh1al2readaddrMask) >> RegisterCh1al2readaddrFieldCh1al2readaddrShift)
}

func (r *RegisterCh1al2readaddrType) SetCh1al2readaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh1al2readaddrFieldCh1al2readaddrMask)|(uint32(value)<<RegisterCh1al2readaddrFieldCh1al2readaddrShift))
}

// RegisterCh1al2writeaddrtrigType Alias for channel 1 WRITE_ADDR register This is a trigger register (0xc). Writing a nonzero value will reload the channel counter and start the channel.
type RegisterCh1al2writeaddrtrigType uint32

func (r *RegisterCh1al2writeaddrtrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh1al2writeaddrtrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh1al2writeaddrtrigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh1al2writeaddrtrigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh1al2writeaddrtrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh1al2writeaddrtrigFieldCh1al2writeaddrtrigShift = 0
	RegisterCh1al2writeaddrtrigFieldCh1al2writeaddrtrigMask  = 0xffffffff
)

func (r *RegisterCh1al2writeaddrtrigType) GetCh1al2writeaddrtrig() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh1al2writeaddrtrigFieldCh1al2writeaddrtrigMask) >> RegisterCh1al2writeaddrtrigFieldCh1al2writeaddrtrigShift)
}

func (r *RegisterCh1al2writeaddrtrigType) SetCh1al2writeaddrtrig(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh1al2writeaddrtrigFieldCh1al2writeaddrtrigMask)|(uint32(value)<<RegisterCh1al2writeaddrtrigFieldCh1al2writeaddrtrigShift))
}

// RegisterCh1al3ctrlType Alias for channel 1 CTRL register
type RegisterCh1al3ctrlType uint32

func (r *RegisterCh1al3ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh1al3ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh1al3ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh1al3ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh1al3ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh1al3ctrlFieldCh1al3ctrlShift = 0
	RegisterCh1al3ctrlFieldCh1al3ctrlMask  = 0xffffffff
)

func (r *RegisterCh1al3ctrlType) GetCh1al3ctrl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh1al3ctrlFieldCh1al3ctrlMask) >> RegisterCh1al3ctrlFieldCh1al3ctrlShift)
}

func (r *RegisterCh1al3ctrlType) SetCh1al3ctrl(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh1al3ctrlFieldCh1al3ctrlMask)|(uint32(value)<<RegisterCh1al3ctrlFieldCh1al3ctrlShift))
}

// RegisterCh1al3writeaddrType Alias for channel 1 WRITE_ADDR register
type RegisterCh1al3writeaddrType uint32

func (r *RegisterCh1al3writeaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh1al3writeaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh1al3writeaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh1al3writeaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh1al3writeaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh1al3writeaddrFieldCh1al3writeaddrShift = 0
	RegisterCh1al3writeaddrFieldCh1al3writeaddrMask  = 0xffffffff
)

func (r *RegisterCh1al3writeaddrType) GetCh1al3writeaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh1al3writeaddrFieldCh1al3writeaddrMask) >> RegisterCh1al3writeaddrFieldCh1al3writeaddrShift)
}

func (r *RegisterCh1al3writeaddrType) SetCh1al3writeaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh1al3writeaddrFieldCh1al3writeaddrMask)|(uint32(value)<<RegisterCh1al3writeaddrFieldCh1al3writeaddrShift))
}

// RegisterCh1al3transcountType Alias for channel 1 TRANS_COUNT register
type RegisterCh1al3transcountType uint32

func (r *RegisterCh1al3transcountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh1al3transcountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh1al3transcountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh1al3transcountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh1al3transcountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh1al3transcountFieldCh1al3transcountShift = 0
	RegisterCh1al3transcountFieldCh1al3transcountMask  = 0xffffffff
)

func (r *RegisterCh1al3transcountType) GetCh1al3transcount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh1al3transcountFieldCh1al3transcountMask) >> RegisterCh1al3transcountFieldCh1al3transcountShift)
}

func (r *RegisterCh1al3transcountType) SetCh1al3transcount(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh1al3transcountFieldCh1al3transcountMask)|(uint32(value)<<RegisterCh1al3transcountFieldCh1al3transcountShift))
}

// RegisterCh1al3readaddrtrigType Alias for channel 1 READ_ADDR register This is a trigger register (0xc). Writing a nonzero value will reload the channel counter and start the channel.
type RegisterCh1al3readaddrtrigType uint32

func (r *RegisterCh1al3readaddrtrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh1al3readaddrtrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh1al3readaddrtrigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh1al3readaddrtrigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh1al3readaddrtrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh1al3readaddrtrigFieldCh1al3readaddrtrigShift = 0
	RegisterCh1al3readaddrtrigFieldCh1al3readaddrtrigMask  = 0xffffffff
)

func (r *RegisterCh1al3readaddrtrigType) GetCh1al3readaddrtrig() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh1al3readaddrtrigFieldCh1al3readaddrtrigMask) >> RegisterCh1al3readaddrtrigFieldCh1al3readaddrtrigShift)
}

func (r *RegisterCh1al3readaddrtrigType) SetCh1al3readaddrtrig(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh1al3readaddrtrigFieldCh1al3readaddrtrigMask)|(uint32(value)<<RegisterCh1al3readaddrtrigFieldCh1al3readaddrtrigShift))
}

// RegisterCh2readaddrType DMA Channel 2 Read Address pointer
type RegisterCh2readaddrType uint32

func (r *RegisterCh2readaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh2readaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh2readaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh2readaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh2readaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh2readaddrFieldCh2readaddrShift = 0
	RegisterCh2readaddrFieldCh2readaddrMask  = 0xffffffff
)

// GetCh2readaddr This register updates automatically each time a read completes. The current value is the next address to be read by this channel.
func (r *RegisterCh2readaddrType) GetCh2readaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh2readaddrFieldCh2readaddrMask) >> RegisterCh2readaddrFieldCh2readaddrShift)
}

// SetCh2readaddr This register updates automatically each time a read completes. The current value is the next address to be read by this channel.
func (r *RegisterCh2readaddrType) SetCh2readaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh2readaddrFieldCh2readaddrMask)|(uint32(value)<<RegisterCh2readaddrFieldCh2readaddrShift))
}

// RegisterCh2writeaddrType DMA Channel 2 Write Address pointer
type RegisterCh2writeaddrType uint32

func (r *RegisterCh2writeaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh2writeaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh2writeaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh2writeaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh2writeaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh2writeaddrFieldCh2writeaddrShift = 0
	RegisterCh2writeaddrFieldCh2writeaddrMask  = 0xffffffff
)

// GetCh2writeaddr This register updates automatically each time a write completes. The current value is the next address to be written by this channel.
func (r *RegisterCh2writeaddrType) GetCh2writeaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh2writeaddrFieldCh2writeaddrMask) >> RegisterCh2writeaddrFieldCh2writeaddrShift)
}

// SetCh2writeaddr This register updates automatically each time a write completes. The current value is the next address to be written by this channel.
func (r *RegisterCh2writeaddrType) SetCh2writeaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh2writeaddrFieldCh2writeaddrMask)|(uint32(value)<<RegisterCh2writeaddrFieldCh2writeaddrShift))
}

// RegisterCh2transcountType DMA Channel 2 Transfer Count
type RegisterCh2transcountType uint32

func (r *RegisterCh2transcountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh2transcountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh2transcountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh2transcountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh2transcountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh2transcountFieldCh2transcountShift = 0
	RegisterCh2transcountFieldCh2transcountMask  = 0xffffffff
)

// GetCh2transcount Program the number of bus transfers a channel will perform before halting. Note that, if transfers are larger than one byte in size, this is not equal to the number of bytes transferred (see CTRL_DATA_SIZE). When the channel is active, reading this register shows the number of transfers remaining, updating automatically each time a write transfer completes. Writing this register sets the RELOAD value for the transfer counter. Each time this channel is triggered, the RELOAD value is copied into the live transfer counter. The channel can be started multiple times, and will perform the same number of transfers each time, as programmed by most recent write. The RELOAD value can be observed at CHx_DBG_TCR. If TRANS_COUNT is used as a trigger, the written value is used immediately as the length of the new transfer sequence, as well as being written to RELOAD.
func (r *RegisterCh2transcountType) GetCh2transcount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh2transcountFieldCh2transcountMask) >> RegisterCh2transcountFieldCh2transcountShift)
}

// SetCh2transcount Program the number of bus transfers a channel will perform before halting. Note that, if transfers are larger than one byte in size, this is not equal to the number of bytes transferred (see CTRL_DATA_SIZE). When the channel is active, reading this register shows the number of transfers remaining, updating automatically each time a write transfer completes. Writing this register sets the RELOAD value for the transfer counter. Each time this channel is triggered, the RELOAD value is copied into the live transfer counter. The channel can be started multiple times, and will perform the same number of transfers each time, as programmed by most recent write. The RELOAD value can be observed at CHx_DBG_TCR. If TRANS_COUNT is used as a trigger, the written value is used immediately as the length of the new transfer sequence, as well as being written to RELOAD.
func (r *RegisterCh2transcountType) SetCh2transcount(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh2transcountFieldCh2transcountMask)|(uint32(value)<<RegisterCh2transcountFieldCh2transcountShift))
}

// RegisterCh2ctrltrigType DMA Channel 2 Control and Status
type RegisterCh2ctrltrigType uint32

func (r *RegisterCh2ctrltrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh2ctrltrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCh2ctrltrigType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCh2ctrltrigType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)&^mask)
}

func (r *RegisterCh2ctrltrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh2ctrltrigFieldEnShift = 0
	RegisterCh2ctrltrigFieldEnMask  = 0x1
)

// GetEn DMA Channel Enable. When 1, the channel will respond to triggering events, which will cause it to become BUSY and start transferring data. When 0, the channel will ignore triggers, stop issuing transfers, and pause the current transfer sequence (i.e. BUSY will remain high if already high)
func (r *RegisterCh2ctrltrigType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2ctrltrigFieldEnMask) != 0
}

// SetEn DMA Channel Enable. When 1, the channel will respond to triggering events, which will cause it to become BUSY and start transferring data. When 0, the channel will ignore triggers, stop issuing transfers, and pause the current transfer sequence (i.e. BUSY will remain high if already high)
func (r *RegisterCh2ctrltrigType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffe)|RegisterCh2ctrltrigFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffe)&^RegisterCh2ctrltrigFieldEnMask)
	}
}

const (
	RegisterCh2ctrltrigFieldHighpriorityShift = 1
	RegisterCh2ctrltrigFieldHighpriorityMask  = 0x2
)

// GetHighpriority HIGH_PRIORITY gives a channel preferential treatment in issue scheduling: in each scheduling round, all high priority channels are considered first, and then only a single low priority channel, before returning to the high priority channels. This only affects the order in which the DMA schedules channels. The DMA's bus priority is not changed. If the DMA is not saturated then a low priority channel will see no loss of throughput.
func (r *RegisterCh2ctrltrigType) GetHighpriority() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2ctrltrigFieldHighpriorityMask) != 0
}

// SetHighpriority HIGH_PRIORITY gives a channel preferential treatment in issue scheduling: in each scheduling round, all high priority channels are considered first, and then only a single low priority channel, before returning to the high priority channels. This only affects the order in which the DMA schedules channels. The DMA's bus priority is not changed. If the DMA is not saturated then a low priority channel will see no loss of throughput.
func (r *RegisterCh2ctrltrigType) SetHighpriority(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffd)|RegisterCh2ctrltrigFieldHighpriorityMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffd)&^RegisterCh2ctrltrigFieldHighpriorityMask)
	}
}

type RegisterCh2ctrltrigFieldData_sizeEnumType uint8

const (
	RegisterCh2ctrltrigFieldDatasizeEnumSize_byte     RegisterCh2ctrltrigFieldData_sizeEnumType = 0x0
	RegisterCh2ctrltrigFieldDatasizeEnumSize_halfword RegisterCh2ctrltrigFieldData_sizeEnumType = 0x1
	RegisterCh2ctrltrigFieldDatasizeEnumSize_word     RegisterCh2ctrltrigFieldData_sizeEnumType = 0x2

	RegisterCh2ctrltrigFieldDatasizeShift = 2
	RegisterCh2ctrltrigFieldDatasizeMask  = 0xc
)

// GetDatasize Set the size of each bus transfer (byte/halfword/word). READ_ADDR and WRITE_ADDR advance by this amount (1/2/4 bytes) with each transfer.
func (r *RegisterCh2ctrltrigType) GetDatasize() RegisterCh2ctrltrigFieldData_sizeEnumType {
	return RegisterCh2ctrltrigFieldData_sizeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh2ctrltrigFieldDatasizeMask) >> RegisterCh2ctrltrigFieldDatasizeShift)
}

// SetDatasize Set the size of each bus transfer (byte/halfword/word). READ_ADDR and WRITE_ADDR advance by this amount (1/2/4 bytes) with each transfer.
func (r *RegisterCh2ctrltrigType) SetDatasize(value RegisterCh2ctrltrigFieldData_sizeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffff3)|(uint32(value)<<RegisterCh2ctrltrigFieldDatasizeShift))
}

const (
	RegisterCh2ctrltrigFieldIncrreadShift = 4
	RegisterCh2ctrltrigFieldIncrreadMask  = 0x10
)

// GetIncrread If 1, the read address increments with each transfer. If 0, each read is directed to the same, initial address. Generally this should be disabled for peripheral-to-memory transfers.
func (r *RegisterCh2ctrltrigType) GetIncrread() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2ctrltrigFieldIncrreadMask) != 0
}

// SetIncrread If 1, the read address increments with each transfer. If 0, each read is directed to the same, initial address. Generally this should be disabled for peripheral-to-memory transfers.
func (r *RegisterCh2ctrltrigType) SetIncrread(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffef)|RegisterCh2ctrltrigFieldIncrreadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffef)&^RegisterCh2ctrltrigFieldIncrreadMask)
	}
}

const (
	RegisterCh2ctrltrigFieldIncrwriteShift = 5
	RegisterCh2ctrltrigFieldIncrwriteMask  = 0x20
)

// GetIncrwrite If 1, the write address increments with each transfer. If 0, each write is directed to the same, initial address. Generally this should be disabled for memory-to-peripheral transfers.
func (r *RegisterCh2ctrltrigType) GetIncrwrite() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2ctrltrigFieldIncrwriteMask) != 0
}

// SetIncrwrite If 1, the write address increments with each transfer. If 0, each write is directed to the same, initial address. Generally this should be disabled for memory-to-peripheral transfers.
func (r *RegisterCh2ctrltrigType) SetIncrwrite(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffdf)|RegisterCh2ctrltrigFieldIncrwriteMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffdf)&^RegisterCh2ctrltrigFieldIncrwriteMask)
	}
}

type RegisterCh2ctrltrigFieldRing_sizeEnumType uint8

const (
	RegisterCh2ctrltrigFieldRingsizeEnumRing_none RegisterCh2ctrltrigFieldRing_sizeEnumType = 0x0

	RegisterCh2ctrltrigFieldRingsizeShift = 6
	RegisterCh2ctrltrigFieldRingsizeMask  = 0x3c0
)

// GetRingsize Size of address wrap region. If 0, don't wrap. For values n > 0, only the lower n bits of the address will change. This wraps the address on a (1 << n) byte boundary, facilitating access to naturally-aligned ring buffers. Ring sizes between 2 and 32768 bytes are possible. This can apply to either read or write addresses, based on value of RING_SEL.
func (r *RegisterCh2ctrltrigType) GetRingsize() RegisterCh2ctrltrigFieldRing_sizeEnumType {
	return RegisterCh2ctrltrigFieldRing_sizeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh2ctrltrigFieldRingsizeMask) >> RegisterCh2ctrltrigFieldRingsizeShift)
}

// SetRingsize Size of address wrap region. If 0, don't wrap. For values n > 0, only the lower n bits of the address will change. This wraps the address on a (1 << n) byte boundary, facilitating access to naturally-aligned ring buffers. Ring sizes between 2 and 32768 bytes are possible. This can apply to either read or write addresses, based on value of RING_SEL.
func (r *RegisterCh2ctrltrigType) SetRingsize(value RegisterCh2ctrltrigFieldRing_sizeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffc3f)|(uint32(value)<<RegisterCh2ctrltrigFieldRingsizeShift))
}

const (
	RegisterCh2ctrltrigFieldRingselShift = 10
	RegisterCh2ctrltrigFieldRingselMask  = 0x400
)

// GetRingsel Select whether RING_SIZE applies to read or write addresses. If 0, read addresses are wrapped on a (1 << RING_SIZE) boundary. If 1, write addresses are wrapped.
func (r *RegisterCh2ctrltrigType) GetRingsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2ctrltrigFieldRingselMask) != 0
}

// SetRingsel Select whether RING_SIZE applies to read or write addresses. If 0, read addresses are wrapped on a (1 << RING_SIZE) boundary. If 1, write addresses are wrapped.
func (r *RegisterCh2ctrltrigType) SetRingsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffbff)|RegisterCh2ctrltrigFieldRingselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffbff)&^RegisterCh2ctrltrigFieldRingselMask)
	}
}

const (
	RegisterCh2ctrltrigFieldChaintoShift = 11
	RegisterCh2ctrltrigFieldChaintoMask  = 0x7800
)

// GetChainto When this channel completes, it will trigger the channel indicated by CHAIN_TO. Disable by setting CHAIN_TO = _(this channel)_.
func (r *RegisterCh2ctrltrigType) GetChainto() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh2ctrltrigFieldChaintoMask) >> RegisterCh2ctrltrigFieldChaintoShift)
}

// SetChainto When this channel completes, it will trigger the channel indicated by CHAIN_TO. Disable by setting CHAIN_TO = _(this channel)_.
func (r *RegisterCh2ctrltrigType) SetChainto(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xff87ff)|(uint32(value)<<RegisterCh2ctrltrigFieldChaintoShift))
}

type RegisterCh2ctrltrigFieldTreq_selEnumType uint8

const (
	// RegisterCh2ctrltrigFieldTreqselEnumPio0_tx0 Select PIO0's TX FIFO 0 as TREQ
	RegisterCh2ctrltrigFieldTreqselEnumPio0_tx0 RegisterCh2ctrltrigFieldTreq_selEnumType = 0x0

	// RegisterCh2ctrltrigFieldTreqselEnumPio0_tx1 Select PIO0's TX FIFO 1 as TREQ
	RegisterCh2ctrltrigFieldTreqselEnumPio0_tx1 RegisterCh2ctrltrigFieldTreq_selEnumType = 0x1

	// RegisterCh2ctrltrigFieldTreqselEnumPio0_tx2 Select PIO0's TX FIFO 2 as TREQ
	RegisterCh2ctrltrigFieldTreqselEnumPio0_tx2 RegisterCh2ctrltrigFieldTreq_selEnumType = 0x2

	// RegisterCh2ctrltrigFieldTreqselEnumPio0_tx3 Select PIO0's TX FIFO 3 as TREQ
	RegisterCh2ctrltrigFieldTreqselEnumPio0_tx3 RegisterCh2ctrltrigFieldTreq_selEnumType = 0x3

	// RegisterCh2ctrltrigFieldTreqselEnumPio0_rx0 Select PIO0's RX FIFO 0 as TREQ
	RegisterCh2ctrltrigFieldTreqselEnumPio0_rx0 RegisterCh2ctrltrigFieldTreq_selEnumType = 0x4

	// RegisterCh2ctrltrigFieldTreqselEnumPio0_rx1 Select PIO0's RX FIFO 1 as TREQ
	RegisterCh2ctrltrigFieldTreqselEnumPio0_rx1 RegisterCh2ctrltrigFieldTreq_selEnumType = 0x5

	// RegisterCh2ctrltrigFieldTreqselEnumPio0_rx2 Select PIO0's RX FIFO 2 as TREQ
	RegisterCh2ctrltrigFieldTreqselEnumPio0_rx2 RegisterCh2ctrltrigFieldTreq_selEnumType = 0x6

	// RegisterCh2ctrltrigFieldTreqselEnumPio0_rx3 Select PIO0's RX FIFO 3 as TREQ
	RegisterCh2ctrltrigFieldTreqselEnumPio0_rx3 RegisterCh2ctrltrigFieldTreq_selEnumType = 0x7

	// RegisterCh2ctrltrigFieldTreqselEnumPio1_tx0 Select PIO1's TX FIFO 0 as TREQ
	RegisterCh2ctrltrigFieldTreqselEnumPio1_tx0 RegisterCh2ctrltrigFieldTreq_selEnumType = 0x8

	// RegisterCh2ctrltrigFieldTreqselEnumPio1_tx1 Select PIO1's TX FIFO 1 as TREQ
	RegisterCh2ctrltrigFieldTreqselEnumPio1_tx1 RegisterCh2ctrltrigFieldTreq_selEnumType = 0x9

	// RegisterCh2ctrltrigFieldTreqselEnumPio1_tx2 Select PIO1's TX FIFO 2 as TREQ
	RegisterCh2ctrltrigFieldTreqselEnumPio1_tx2 RegisterCh2ctrltrigFieldTreq_selEnumType = 0xa

	// RegisterCh2ctrltrigFieldTreqselEnumPio1_tx3 Select PIO1's TX FIFO 3 as TREQ
	RegisterCh2ctrltrigFieldTreqselEnumPio1_tx3 RegisterCh2ctrltrigFieldTreq_selEnumType = 0xb

	// RegisterCh2ctrltrigFieldTreqselEnumPio1_rx0 Select PIO1's RX FIFO 0 as TREQ
	RegisterCh2ctrltrigFieldTreqselEnumPio1_rx0 RegisterCh2ctrltrigFieldTreq_selEnumType = 0xc

	// RegisterCh2ctrltrigFieldTreqselEnumPio1_rx1 Select PIO1's RX FIFO 1 as TREQ
	RegisterCh2ctrltrigFieldTreqselEnumPio1_rx1 RegisterCh2ctrltrigFieldTreq_selEnumType = 0xd

	// RegisterCh2ctrltrigFieldTreqselEnumPio1_rx2 Select PIO1's RX FIFO 2 as TREQ
	RegisterCh2ctrltrigFieldTreqselEnumPio1_rx2 RegisterCh2ctrltrigFieldTreq_selEnumType = 0xe

	// RegisterCh2ctrltrigFieldTreqselEnumPio1_rx3 Select PIO1's RX FIFO 3 as TREQ
	RegisterCh2ctrltrigFieldTreqselEnumPio1_rx3 RegisterCh2ctrltrigFieldTreq_selEnumType = 0xf

	// RegisterCh2ctrltrigFieldTreqselEnumSpi0_tx Select SPI0's TX FIFO as TREQ
	RegisterCh2ctrltrigFieldTreqselEnumSpi0_tx RegisterCh2ctrltrigFieldTreq_selEnumType = 0x10

	// RegisterCh2ctrltrigFieldTreqselEnumSpi0_rx Select SPI0's RX FIFO as TREQ
	RegisterCh2ctrltrigFieldTreqselEnumSpi0_rx RegisterCh2ctrltrigFieldTreq_selEnumType = 0x11

	// RegisterCh2ctrltrigFieldTreqselEnumSpi1_tx Select SPI1's TX FIFO as TREQ
	RegisterCh2ctrltrigFieldTreqselEnumSpi1_tx RegisterCh2ctrltrigFieldTreq_selEnumType = 0x12

	// RegisterCh2ctrltrigFieldTreqselEnumSpi1_rx Select SPI1's RX FIFO as TREQ
	RegisterCh2ctrltrigFieldTreqselEnumSpi1_rx RegisterCh2ctrltrigFieldTreq_selEnumType = 0x13

	// RegisterCh2ctrltrigFieldTreqselEnumUart0_tx Select UART0's TX FIFO as TREQ
	RegisterCh2ctrltrigFieldTreqselEnumUart0_tx RegisterCh2ctrltrigFieldTreq_selEnumType = 0x14

	// RegisterCh2ctrltrigFieldTreqselEnumUart0_rx Select UART0's RX FIFO as TREQ
	RegisterCh2ctrltrigFieldTreqselEnumUart0_rx RegisterCh2ctrltrigFieldTreq_selEnumType = 0x15

	// RegisterCh2ctrltrigFieldTreqselEnumUart1_tx Select UART1's TX FIFO as TREQ
	RegisterCh2ctrltrigFieldTreqselEnumUart1_tx RegisterCh2ctrltrigFieldTreq_selEnumType = 0x16

	// RegisterCh2ctrltrigFieldTreqselEnumUart1_rx Select UART1's RX FIFO as TREQ
	RegisterCh2ctrltrigFieldTreqselEnumUart1_rx RegisterCh2ctrltrigFieldTreq_selEnumType = 0x17

	// RegisterCh2ctrltrigFieldTreqselEnumPwm_wrap0 Select PWM Counter 0's Wrap Value as TREQ
	RegisterCh2ctrltrigFieldTreqselEnumPwm_wrap0 RegisterCh2ctrltrigFieldTreq_selEnumType = 0x18

	// RegisterCh2ctrltrigFieldTreqselEnumPwm_wrap1 Select PWM Counter 1's Wrap Value as TREQ
	RegisterCh2ctrltrigFieldTreqselEnumPwm_wrap1 RegisterCh2ctrltrigFieldTreq_selEnumType = 0x19

	// RegisterCh2ctrltrigFieldTreqselEnumPwm_wrap2 Select PWM Counter 2's Wrap Value as TREQ
	RegisterCh2ctrltrigFieldTreqselEnumPwm_wrap2 RegisterCh2ctrltrigFieldTreq_selEnumType = 0x1a

	// RegisterCh2ctrltrigFieldTreqselEnumPwm_wrap3 Select PWM Counter 3's Wrap Value as TREQ
	RegisterCh2ctrltrigFieldTreqselEnumPwm_wrap3 RegisterCh2ctrltrigFieldTreq_selEnumType = 0x1b

	// RegisterCh2ctrltrigFieldTreqselEnumPwm_wrap4 Select PWM Counter 4's Wrap Value as TREQ
	RegisterCh2ctrltrigFieldTreqselEnumPwm_wrap4 RegisterCh2ctrltrigFieldTreq_selEnumType = 0x1c

	// RegisterCh2ctrltrigFieldTreqselEnumPwm_wrap5 Select PWM Counter 5's Wrap Value as TREQ
	RegisterCh2ctrltrigFieldTreqselEnumPwm_wrap5 RegisterCh2ctrltrigFieldTreq_selEnumType = 0x1d

	// RegisterCh2ctrltrigFieldTreqselEnumPwm_wrap6 Select PWM Counter 6's Wrap Value as TREQ
	RegisterCh2ctrltrigFieldTreqselEnumPwm_wrap6 RegisterCh2ctrltrigFieldTreq_selEnumType = 0x1e

	// RegisterCh2ctrltrigFieldTreqselEnumPwm_wrap7 Select PWM Counter 7's Wrap Value as TREQ
	RegisterCh2ctrltrigFieldTreqselEnumPwm_wrap7 RegisterCh2ctrltrigFieldTreq_selEnumType = 0x1f

	// RegisterCh2ctrltrigFieldTreqselEnumI2c0_tx Select I2C0's TX FIFO as TREQ
	RegisterCh2ctrltrigFieldTreqselEnumI2c0_tx RegisterCh2ctrltrigFieldTreq_selEnumType = 0x20

	// RegisterCh2ctrltrigFieldTreqselEnumI2c0_rx Select I2C0's RX FIFO as TREQ
	RegisterCh2ctrltrigFieldTreqselEnumI2c0_rx RegisterCh2ctrltrigFieldTreq_selEnumType = 0x21

	// RegisterCh2ctrltrigFieldTreqselEnumI2c1_tx Select I2C1's TX FIFO as TREQ
	RegisterCh2ctrltrigFieldTreqselEnumI2c1_tx RegisterCh2ctrltrigFieldTreq_selEnumType = 0x22

	// RegisterCh2ctrltrigFieldTreqselEnumI2c1_rx Select I2C1's RX FIFO as TREQ
	RegisterCh2ctrltrigFieldTreqselEnumI2c1_rx RegisterCh2ctrltrigFieldTreq_selEnumType = 0x23

	// RegisterCh2ctrltrigFieldTreqselEnumAdc Select the ADC as TREQ
	RegisterCh2ctrltrigFieldTreqselEnumAdc RegisterCh2ctrltrigFieldTreq_selEnumType = 0x24

	// RegisterCh2ctrltrigFieldTreqselEnumXip_stream Select the XIP Streaming FIFO as TREQ
	RegisterCh2ctrltrigFieldTreqselEnumXip_stream RegisterCh2ctrltrigFieldTreq_selEnumType = 0x25

	// RegisterCh2ctrltrigFieldTreqselEnumXip_ssitx Select the XIP SSI TX FIFO as TREQ
	RegisterCh2ctrltrigFieldTreqselEnumXip_ssitx RegisterCh2ctrltrigFieldTreq_selEnumType = 0x26

	// RegisterCh2ctrltrigFieldTreqselEnumXip_ssirx Select the XIP SSI RX FIFO as TREQ
	RegisterCh2ctrltrigFieldTreqselEnumXip_ssirx RegisterCh2ctrltrigFieldTreq_selEnumType = 0x27

	// RegisterCh2ctrltrigFieldTreqselEnumTimer0 Select Timer 0 as TREQ
	RegisterCh2ctrltrigFieldTreqselEnumTimer0 RegisterCh2ctrltrigFieldTreq_selEnumType = 0x3b

	// RegisterCh2ctrltrigFieldTreqselEnumTimer1 Select Timer 1 as TREQ
	RegisterCh2ctrltrigFieldTreqselEnumTimer1 RegisterCh2ctrltrigFieldTreq_selEnumType = 0x3c

	// RegisterCh2ctrltrigFieldTreqselEnumTimer2 Select Timer 2 as TREQ (Optional)
	RegisterCh2ctrltrigFieldTreqselEnumTimer2 RegisterCh2ctrltrigFieldTreq_selEnumType = 0x3d

	// RegisterCh2ctrltrigFieldTreqselEnumTimer3 Select Timer 3 as TREQ (Optional)
	RegisterCh2ctrltrigFieldTreqselEnumTimer3 RegisterCh2ctrltrigFieldTreq_selEnumType = 0x3e

	// RegisterCh2ctrltrigFieldTreqselEnumPermanent Permanent request, for unpaced transfers.
	RegisterCh2ctrltrigFieldTreqselEnumPermanent RegisterCh2ctrltrigFieldTreq_selEnumType = 0x3f

	RegisterCh2ctrltrigFieldTreqselShift = 15
	RegisterCh2ctrltrigFieldTreqselMask  = 0x1f8000
)

// GetTreqsel Select a Transfer Request signal. The channel uses the transfer request signal to pace its data transfer rate. Sources for TREQ signals are internal (TIMERS) or external (DREQ, a Data Request from the system). 0x0 to 0x3a -> select DREQ n as TREQ
func (r *RegisterCh2ctrltrigType) GetTreqsel() RegisterCh2ctrltrigFieldTreq_selEnumType {
	return RegisterCh2ctrltrigFieldTreq_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh2ctrltrigFieldTreqselMask) >> RegisterCh2ctrltrigFieldTreqselShift)
}

// SetTreqsel Select a Transfer Request signal. The channel uses the transfer request signal to pace its data transfer rate. Sources for TREQ signals are internal (TIMERS) or external (DREQ, a Data Request from the system). 0x0 to 0x3a -> select DREQ n as TREQ
func (r *RegisterCh2ctrltrigType) SetTreqsel(value RegisterCh2ctrltrigFieldTreq_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xe07fff)|(uint32(value)<<RegisterCh2ctrltrigFieldTreqselShift))
}

const (
	RegisterCh2ctrltrigFieldIrqquietShift = 21
	RegisterCh2ctrltrigFieldIrqquietMask  = 0x200000
)

// GetIrqquiet In QUIET mode, the channel does not generate IRQs at the end of every transfer block. Instead, an IRQ is raised when NULL is written to a trigger register, indicating the end of a control block chain. This reduces the number of interrupts to be serviced by the CPU when transferring a DMA chain of many small control blocks.
func (r *RegisterCh2ctrltrigType) GetIrqquiet() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2ctrltrigFieldIrqquietMask) != 0
}

// SetIrqquiet In QUIET mode, the channel does not generate IRQs at the end of every transfer block. Instead, an IRQ is raised when NULL is written to a trigger register, indicating the end of a control block chain. This reduces the number of interrupts to be serviced by the CPU when transferring a DMA chain of many small control blocks.
func (r *RegisterCh2ctrltrigType) SetIrqquiet(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdfffff)|RegisterCh2ctrltrigFieldIrqquietMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdfffff)&^RegisterCh2ctrltrigFieldIrqquietMask)
	}
}

const (
	RegisterCh2ctrltrigFieldBswapShift = 22
	RegisterCh2ctrltrigFieldBswapMask  = 0x400000
)

// GetBswap Apply byte-swap transformation to DMA data. For byte data, this has no effect. For halfword data, the two bytes of each halfword are swapped. For word data, the four bytes of each word are swapped to reverse order.
func (r *RegisterCh2ctrltrigType) GetBswap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2ctrltrigFieldBswapMask) != 0
}

// SetBswap Apply byte-swap transformation to DMA data. For byte data, this has no effect. For halfword data, the two bytes of each halfword are swapped. For word data, the four bytes of each word are swapped to reverse order.
func (r *RegisterCh2ctrltrigType) SetBswap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbfffff)|RegisterCh2ctrltrigFieldBswapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbfffff)&^RegisterCh2ctrltrigFieldBswapMask)
	}
}

const (
	RegisterCh2ctrltrigFieldSniffenShift = 23
	RegisterCh2ctrltrigFieldSniffenMask  = 0x800000
)

// GetSniffen If 1, this channel's data transfers are visible to the sniff hardware, and each transfer will advance the state of the checksum. This only applies if the sniff hardware is enabled, and has this channel selected. This allows checksum to be enabled or disabled on a per-control- block basis.
func (r *RegisterCh2ctrltrigType) GetSniffen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2ctrltrigFieldSniffenMask) != 0
}

// SetSniffen If 1, this channel's data transfers are visible to the sniff hardware, and each transfer will advance the state of the checksum. This only applies if the sniff hardware is enabled, and has this channel selected. This allows checksum to be enabled or disabled on a per-control- block basis.
func (r *RegisterCh2ctrltrigType) SetSniffen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fffff)|RegisterCh2ctrltrigFieldSniffenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fffff)&^RegisterCh2ctrltrigFieldSniffenMask)
	}
}

const (
	RegisterCh2ctrltrigFieldBusyShift = 24
	RegisterCh2ctrltrigFieldBusyMask  = 0x1000000
)

// GetBusy This flag goes high when the channel starts a new transfer sequence, and low when the last transfer of that sequence completes. Clearing EN while BUSY is high pauses the channel, and BUSY will stay high while paused. To terminate a sequence early (and clear the BUSY flag), see CHAN_ABORT.
func (r *RegisterCh2ctrltrigType) GetBusy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2ctrltrigFieldBusyMask) != 0
}

const (
	RegisterCh2ctrltrigFieldWriteerrorShift = 29
	RegisterCh2ctrltrigFieldWriteerrorMask  = 0x20000000
)

// GetWriteerror If 1, the channel received a write bus error. Write one to clear. WRITE_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 5 transfers later)
func (r *RegisterCh2ctrltrigType) GetWriteerror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2ctrltrigFieldWriteerrorMask) != 0
}

// ClearWriteerror If 1, the channel received a write bus error. Write one to clear. WRITE_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 5 transfers later)
//
// ClearWriteerror clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCh2ctrltrigType) ClearWriteerror() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)|RegisterCh2ctrltrigFieldWriteerrorMask)
}

const (
	RegisterCh2ctrltrigFieldReaderrorShift = 30
	RegisterCh2ctrltrigFieldReaderrorMask  = 0x40000000
)

// GetReaderror If 1, the channel received a read bus error. Write one to clear. READ_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 3 transfers later)
func (r *RegisterCh2ctrltrigType) GetReaderror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2ctrltrigFieldReaderrorMask) != 0
}

// ClearReaderror If 1, the channel received a read bus error. Write one to clear. READ_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 3 transfers later)
//
// ClearReaderror clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCh2ctrltrigType) ClearReaderror() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)|RegisterCh2ctrltrigFieldReaderrorMask)
}

const (
	RegisterCh2ctrltrigFieldAhberrorShift = 31
	RegisterCh2ctrltrigFieldAhberrorMask  = 0x80000000
)

// GetAhberror Logical OR of the READ_ERROR and WRITE_ERROR flags. The channel halts when it encounters any bus error, and always raises its channel IRQ flag.
func (r *RegisterCh2ctrltrigType) GetAhberror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2ctrltrigFieldAhberrorMask) != 0
}

// RegisterCh2al1ctrlType Alias for channel 2 CTRL register
type RegisterCh2al1ctrlType uint32

func (r *RegisterCh2al1ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh2al1ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh2al1ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh2al1ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh2al1ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh2al1ctrlFieldCh2al1ctrlShift = 0
	RegisterCh2al1ctrlFieldCh2al1ctrlMask  = 0xffffffff
)

func (r *RegisterCh2al1ctrlType) GetCh2al1ctrl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh2al1ctrlFieldCh2al1ctrlMask) >> RegisterCh2al1ctrlFieldCh2al1ctrlShift)
}

func (r *RegisterCh2al1ctrlType) SetCh2al1ctrl(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh2al1ctrlFieldCh2al1ctrlMask)|(uint32(value)<<RegisterCh2al1ctrlFieldCh2al1ctrlShift))
}

// RegisterCh2al1readaddrType Alias for channel 2 READ_ADDR register
type RegisterCh2al1readaddrType uint32

func (r *RegisterCh2al1readaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh2al1readaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh2al1readaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh2al1readaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh2al1readaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh2al1readaddrFieldCh2al1readaddrShift = 0
	RegisterCh2al1readaddrFieldCh2al1readaddrMask  = 0xffffffff
)

func (r *RegisterCh2al1readaddrType) GetCh2al1readaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh2al1readaddrFieldCh2al1readaddrMask) >> RegisterCh2al1readaddrFieldCh2al1readaddrShift)
}

func (r *RegisterCh2al1readaddrType) SetCh2al1readaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh2al1readaddrFieldCh2al1readaddrMask)|(uint32(value)<<RegisterCh2al1readaddrFieldCh2al1readaddrShift))
}

// RegisterCh2al1writeaddrType Alias for channel 2 WRITE_ADDR register
type RegisterCh2al1writeaddrType uint32

func (r *RegisterCh2al1writeaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh2al1writeaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh2al1writeaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh2al1writeaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh2al1writeaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh2al1writeaddrFieldCh2al1writeaddrShift = 0
	RegisterCh2al1writeaddrFieldCh2al1writeaddrMask  = 0xffffffff
)

func (r *RegisterCh2al1writeaddrType) GetCh2al1writeaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh2al1writeaddrFieldCh2al1writeaddrMask) >> RegisterCh2al1writeaddrFieldCh2al1writeaddrShift)
}

func (r *RegisterCh2al1writeaddrType) SetCh2al1writeaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh2al1writeaddrFieldCh2al1writeaddrMask)|(uint32(value)<<RegisterCh2al1writeaddrFieldCh2al1writeaddrShift))
}

// RegisterCh2al1transcounttrigType Alias for channel 2 TRANS_COUNT register This is a trigger register (0xc). Writing a nonzero value will reload the channel counter and start the channel.
type RegisterCh2al1transcounttrigType uint32

func (r *RegisterCh2al1transcounttrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh2al1transcounttrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh2al1transcounttrigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh2al1transcounttrigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh2al1transcounttrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh2al1transcounttrigFieldCh2al1transcounttrigShift = 0
	RegisterCh2al1transcounttrigFieldCh2al1transcounttrigMask  = 0xffffffff
)

func (r *RegisterCh2al1transcounttrigType) GetCh2al1transcounttrig() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh2al1transcounttrigFieldCh2al1transcounttrigMask) >> RegisterCh2al1transcounttrigFieldCh2al1transcounttrigShift)
}

func (r *RegisterCh2al1transcounttrigType) SetCh2al1transcounttrig(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh2al1transcounttrigFieldCh2al1transcounttrigMask)|(uint32(value)<<RegisterCh2al1transcounttrigFieldCh2al1transcounttrigShift))
}

// RegisterCh2al2ctrlType Alias for channel 2 CTRL register
type RegisterCh2al2ctrlType uint32

func (r *RegisterCh2al2ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh2al2ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh2al2ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh2al2ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh2al2ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh2al2ctrlFieldCh2al2ctrlShift = 0
	RegisterCh2al2ctrlFieldCh2al2ctrlMask  = 0xffffffff
)

func (r *RegisterCh2al2ctrlType) GetCh2al2ctrl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh2al2ctrlFieldCh2al2ctrlMask) >> RegisterCh2al2ctrlFieldCh2al2ctrlShift)
}

func (r *RegisterCh2al2ctrlType) SetCh2al2ctrl(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh2al2ctrlFieldCh2al2ctrlMask)|(uint32(value)<<RegisterCh2al2ctrlFieldCh2al2ctrlShift))
}

// RegisterCh2al2transcountType Alias for channel 2 TRANS_COUNT register
type RegisterCh2al2transcountType uint32

func (r *RegisterCh2al2transcountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh2al2transcountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh2al2transcountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh2al2transcountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh2al2transcountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh2al2transcountFieldCh2al2transcountShift = 0
	RegisterCh2al2transcountFieldCh2al2transcountMask  = 0xffffffff
)

func (r *RegisterCh2al2transcountType) GetCh2al2transcount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh2al2transcountFieldCh2al2transcountMask) >> RegisterCh2al2transcountFieldCh2al2transcountShift)
}

func (r *RegisterCh2al2transcountType) SetCh2al2transcount(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh2al2transcountFieldCh2al2transcountMask)|(uint32(value)<<RegisterCh2al2transcountFieldCh2al2transcountShift))
}

// RegisterCh2al2readaddrType Alias for channel 2 READ_ADDR register
type RegisterCh2al2readaddrType uint32

func (r *RegisterCh2al2readaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh2al2readaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh2al2readaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh2al2readaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh2al2readaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh2al2readaddrFieldCh2al2readaddrShift = 0
	RegisterCh2al2readaddrFieldCh2al2readaddrMask  = 0xffffffff
)

func (r *RegisterCh2al2readaddrType) GetCh2al2readaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh2al2readaddrFieldCh2al2readaddrMask) >> RegisterCh2al2readaddrFieldCh2al2readaddrShift)
}

func (r *RegisterCh2al2readaddrType) SetCh2al2readaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh2al2readaddrFieldCh2al2readaddrMask)|(uint32(value)<<RegisterCh2al2readaddrFieldCh2al2readaddrShift))
}

// RegisterCh2al2writeaddrtrigType Alias for channel 2 WRITE_ADDR register This is a trigger register (0xc). Writing a nonzero value will reload the channel counter and start the channel.
type RegisterCh2al2writeaddrtrigType uint32

func (r *RegisterCh2al2writeaddrtrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh2al2writeaddrtrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh2al2writeaddrtrigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh2al2writeaddrtrigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh2al2writeaddrtrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh2al2writeaddrtrigFieldCh2al2writeaddrtrigShift = 0
	RegisterCh2al2writeaddrtrigFieldCh2al2writeaddrtrigMask  = 0xffffffff
)

func (r *RegisterCh2al2writeaddrtrigType) GetCh2al2writeaddrtrig() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh2al2writeaddrtrigFieldCh2al2writeaddrtrigMask) >> RegisterCh2al2writeaddrtrigFieldCh2al2writeaddrtrigShift)
}

func (r *RegisterCh2al2writeaddrtrigType) SetCh2al2writeaddrtrig(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh2al2writeaddrtrigFieldCh2al2writeaddrtrigMask)|(uint32(value)<<RegisterCh2al2writeaddrtrigFieldCh2al2writeaddrtrigShift))
}

// RegisterCh2al3ctrlType Alias for channel 2 CTRL register
type RegisterCh2al3ctrlType uint32

func (r *RegisterCh2al3ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh2al3ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh2al3ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh2al3ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh2al3ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh2al3ctrlFieldCh2al3ctrlShift = 0
	RegisterCh2al3ctrlFieldCh2al3ctrlMask  = 0xffffffff
)

func (r *RegisterCh2al3ctrlType) GetCh2al3ctrl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh2al3ctrlFieldCh2al3ctrlMask) >> RegisterCh2al3ctrlFieldCh2al3ctrlShift)
}

func (r *RegisterCh2al3ctrlType) SetCh2al3ctrl(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh2al3ctrlFieldCh2al3ctrlMask)|(uint32(value)<<RegisterCh2al3ctrlFieldCh2al3ctrlShift))
}

// RegisterCh2al3writeaddrType Alias for channel 2 WRITE_ADDR register
type RegisterCh2al3writeaddrType uint32

func (r *RegisterCh2al3writeaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh2al3writeaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh2al3writeaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh2al3writeaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh2al3writeaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh2al3writeaddrFieldCh2al3writeaddrShift = 0
	RegisterCh2al3writeaddrFieldCh2al3writeaddrMask  = 0xffffffff
)

func (r *RegisterCh2al3writeaddrType) GetCh2al3writeaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh2al3writeaddrFieldCh2al3writeaddrMask) >> RegisterCh2al3writeaddrFieldCh2al3writeaddrShift)
}

func (r *RegisterCh2al3writeaddrType) SetCh2al3writeaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh2al3writeaddrFieldCh2al3writeaddrMask)|(uint32(value)<<RegisterCh2al3writeaddrFieldCh2al3writeaddrShift))
}

// RegisterCh2al3transcountType Alias for channel 2 TRANS_COUNT register
type RegisterCh2al3transcountType uint32

func (r *RegisterCh2al3transcountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh2al3transcountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh2al3transcountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh2al3transcountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh2al3transcountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh2al3transcountFieldCh2al3transcountShift = 0
	RegisterCh2al3transcountFieldCh2al3transcountMask  = 0xffffffff
)

func (r *RegisterCh2al3transcountType) GetCh2al3transcount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh2al3transcountFieldCh2al3transcountMask) >> RegisterCh2al3transcountFieldCh2al3transcountShift)
}

func (r *RegisterCh2al3transcountType) SetCh2al3transcount(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh2al3transcountFieldCh2al3transcountMask)|(uint32(value)<<RegisterCh2al3transcountFieldCh2al3transcountShift))
}

// RegisterCh2al3readaddrtrigType Alias for channel 2 READ_ADDR register This is a trigger register (0xc). Writing a nonzero value will reload the channel counter and start the channel.
type RegisterCh2al3readaddrtrigType uint32

func (r *RegisterCh2al3readaddrtrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh2al3readaddrtrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh2al3readaddrtrigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh2al3readaddrtrigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh2al3readaddrtrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh2al3readaddrtrigFieldCh2al3readaddrtrigShift = 0
	RegisterCh2al3readaddrtrigFieldCh2al3readaddrtrigMask  = 0xffffffff
)

func (r *RegisterCh2al3readaddrtrigType) GetCh2al3readaddrtrig() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh2al3readaddrtrigFieldCh2al3readaddrtrigMask) >> RegisterCh2al3readaddrtrigFieldCh2al3readaddrtrigShift)
}

func (r *RegisterCh2al3readaddrtrigType) SetCh2al3readaddrtrig(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh2al3readaddrtrigFieldCh2al3readaddrtrigMask)|(uint32(value)<<RegisterCh2al3readaddrtrigFieldCh2al3readaddrtrigShift))
}

// RegisterCh3readaddrType DMA Channel 3 Read Address pointer
type RegisterCh3readaddrType uint32

func (r *RegisterCh3readaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh3readaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh3readaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh3readaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh3readaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh3readaddrFieldCh3readaddrShift = 0
	RegisterCh3readaddrFieldCh3readaddrMask  = 0xffffffff
)

// GetCh3readaddr This register updates automatically each time a read completes. The current value is the next address to be read by this channel.
func (r *RegisterCh3readaddrType) GetCh3readaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh3readaddrFieldCh3readaddrMask) >> RegisterCh3readaddrFieldCh3readaddrShift)
}

// SetCh3readaddr This register updates automatically each time a read completes. The current value is the next address to be read by this channel.
func (r *RegisterCh3readaddrType) SetCh3readaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh3readaddrFieldCh3readaddrMask)|(uint32(value)<<RegisterCh3readaddrFieldCh3readaddrShift))
}

// RegisterCh3writeaddrType DMA Channel 3 Write Address pointer
type RegisterCh3writeaddrType uint32

func (r *RegisterCh3writeaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh3writeaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh3writeaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh3writeaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh3writeaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh3writeaddrFieldCh3writeaddrShift = 0
	RegisterCh3writeaddrFieldCh3writeaddrMask  = 0xffffffff
)

// GetCh3writeaddr This register updates automatically each time a write completes. The current value is the next address to be written by this channel.
func (r *RegisterCh3writeaddrType) GetCh3writeaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh3writeaddrFieldCh3writeaddrMask) >> RegisterCh3writeaddrFieldCh3writeaddrShift)
}

// SetCh3writeaddr This register updates automatically each time a write completes. The current value is the next address to be written by this channel.
func (r *RegisterCh3writeaddrType) SetCh3writeaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh3writeaddrFieldCh3writeaddrMask)|(uint32(value)<<RegisterCh3writeaddrFieldCh3writeaddrShift))
}

// RegisterCh3transcountType DMA Channel 3 Transfer Count
type RegisterCh3transcountType uint32

func (r *RegisterCh3transcountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh3transcountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh3transcountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh3transcountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh3transcountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh3transcountFieldCh3transcountShift = 0
	RegisterCh3transcountFieldCh3transcountMask  = 0xffffffff
)

// GetCh3transcount Program the number of bus transfers a channel will perform before halting. Note that, if transfers are larger than one byte in size, this is not equal to the number of bytes transferred (see CTRL_DATA_SIZE). When the channel is active, reading this register shows the number of transfers remaining, updating automatically each time a write transfer completes. Writing this register sets the RELOAD value for the transfer counter. Each time this channel is triggered, the RELOAD value is copied into the live transfer counter. The channel can be started multiple times, and will perform the same number of transfers each time, as programmed by most recent write. The RELOAD value can be observed at CHx_DBG_TCR. If TRANS_COUNT is used as a trigger, the written value is used immediately as the length of the new transfer sequence, as well as being written to RELOAD.
func (r *RegisterCh3transcountType) GetCh3transcount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh3transcountFieldCh3transcountMask) >> RegisterCh3transcountFieldCh3transcountShift)
}

// SetCh3transcount Program the number of bus transfers a channel will perform before halting. Note that, if transfers are larger than one byte in size, this is not equal to the number of bytes transferred (see CTRL_DATA_SIZE). When the channel is active, reading this register shows the number of transfers remaining, updating automatically each time a write transfer completes. Writing this register sets the RELOAD value for the transfer counter. Each time this channel is triggered, the RELOAD value is copied into the live transfer counter. The channel can be started multiple times, and will perform the same number of transfers each time, as programmed by most recent write. The RELOAD value can be observed at CHx_DBG_TCR. If TRANS_COUNT is used as a trigger, the written value is used immediately as the length of the new transfer sequence, as well as being written to RELOAD.
func (r *RegisterCh3transcountType) SetCh3transcount(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh3transcountFieldCh3transcountMask)|(uint32(value)<<RegisterCh3transcountFieldCh3transcountShift))
}

// RegisterCh3ctrltrigType DMA Channel 3 Control and Status
type RegisterCh3ctrltrigType uint32

func (r *RegisterCh3ctrltrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh3ctrltrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCh3ctrltrigType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCh3ctrltrigType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)&^mask)
}

func (r *RegisterCh3ctrltrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh3ctrltrigFieldEnShift = 0
	RegisterCh3ctrltrigFieldEnMask  = 0x1
)

// GetEn DMA Channel Enable. When 1, the channel will respond to triggering events, which will cause it to become BUSY and start transferring data. When 0, the channel will ignore triggers, stop issuing transfers, and pause the current transfer sequence (i.e. BUSY will remain high if already high)
func (r *RegisterCh3ctrltrigType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3ctrltrigFieldEnMask) != 0
}

// SetEn DMA Channel Enable. When 1, the channel will respond to triggering events, which will cause it to become BUSY and start transferring data. When 0, the channel will ignore triggers, stop issuing transfers, and pause the current transfer sequence (i.e. BUSY will remain high if already high)
func (r *RegisterCh3ctrltrigType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffe)|RegisterCh3ctrltrigFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffe)&^RegisterCh3ctrltrigFieldEnMask)
	}
}

const (
	RegisterCh3ctrltrigFieldHighpriorityShift = 1
	RegisterCh3ctrltrigFieldHighpriorityMask  = 0x2
)

// GetHighpriority HIGH_PRIORITY gives a channel preferential treatment in issue scheduling: in each scheduling round, all high priority channels are considered first, and then only a single low priority channel, before returning to the high priority channels. This only affects the order in which the DMA schedules channels. The DMA's bus priority is not changed. If the DMA is not saturated then a low priority channel will see no loss of throughput.
func (r *RegisterCh3ctrltrigType) GetHighpriority() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3ctrltrigFieldHighpriorityMask) != 0
}

// SetHighpriority HIGH_PRIORITY gives a channel preferential treatment in issue scheduling: in each scheduling round, all high priority channels are considered first, and then only a single low priority channel, before returning to the high priority channels. This only affects the order in which the DMA schedules channels. The DMA's bus priority is not changed. If the DMA is not saturated then a low priority channel will see no loss of throughput.
func (r *RegisterCh3ctrltrigType) SetHighpriority(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffd)|RegisterCh3ctrltrigFieldHighpriorityMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffd)&^RegisterCh3ctrltrigFieldHighpriorityMask)
	}
}

type RegisterCh3ctrltrigFieldData_sizeEnumType uint8

const (
	RegisterCh3ctrltrigFieldDatasizeEnumSize_byte     RegisterCh3ctrltrigFieldData_sizeEnumType = 0x0
	RegisterCh3ctrltrigFieldDatasizeEnumSize_halfword RegisterCh3ctrltrigFieldData_sizeEnumType = 0x1
	RegisterCh3ctrltrigFieldDatasizeEnumSize_word     RegisterCh3ctrltrigFieldData_sizeEnumType = 0x2

	RegisterCh3ctrltrigFieldDatasizeShift = 2
	RegisterCh3ctrltrigFieldDatasizeMask  = 0xc
)

// GetDatasize Set the size of each bus transfer (byte/halfword/word). READ_ADDR and WRITE_ADDR advance by this amount (1/2/4 bytes) with each transfer.
func (r *RegisterCh3ctrltrigType) GetDatasize() RegisterCh3ctrltrigFieldData_sizeEnumType {
	return RegisterCh3ctrltrigFieldData_sizeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh3ctrltrigFieldDatasizeMask) >> RegisterCh3ctrltrigFieldDatasizeShift)
}

// SetDatasize Set the size of each bus transfer (byte/halfword/word). READ_ADDR and WRITE_ADDR advance by this amount (1/2/4 bytes) with each transfer.
func (r *RegisterCh3ctrltrigType) SetDatasize(value RegisterCh3ctrltrigFieldData_sizeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffff3)|(uint32(value)<<RegisterCh3ctrltrigFieldDatasizeShift))
}

const (
	RegisterCh3ctrltrigFieldIncrreadShift = 4
	RegisterCh3ctrltrigFieldIncrreadMask  = 0x10
)

// GetIncrread If 1, the read address increments with each transfer. If 0, each read is directed to the same, initial address. Generally this should be disabled for peripheral-to-memory transfers.
func (r *RegisterCh3ctrltrigType) GetIncrread() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3ctrltrigFieldIncrreadMask) != 0
}

// SetIncrread If 1, the read address increments with each transfer. If 0, each read is directed to the same, initial address. Generally this should be disabled for peripheral-to-memory transfers.
func (r *RegisterCh3ctrltrigType) SetIncrread(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffef)|RegisterCh3ctrltrigFieldIncrreadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffef)&^RegisterCh3ctrltrigFieldIncrreadMask)
	}
}

const (
	RegisterCh3ctrltrigFieldIncrwriteShift = 5
	RegisterCh3ctrltrigFieldIncrwriteMask  = 0x20
)

// GetIncrwrite If 1, the write address increments with each transfer. If 0, each write is directed to the same, initial address. Generally this should be disabled for memory-to-peripheral transfers.
func (r *RegisterCh3ctrltrigType) GetIncrwrite() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3ctrltrigFieldIncrwriteMask) != 0
}

// SetIncrwrite If 1, the write address increments with each transfer. If 0, each write is directed to the same, initial address. Generally this should be disabled for memory-to-peripheral transfers.
func (r *RegisterCh3ctrltrigType) SetIncrwrite(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffdf)|RegisterCh3ctrltrigFieldIncrwriteMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffdf)&^RegisterCh3ctrltrigFieldIncrwriteMask)
	}
}

type RegisterCh3ctrltrigFieldRing_sizeEnumType uint8

const (
	RegisterCh3ctrltrigFieldRingsizeEnumRing_none RegisterCh3ctrltrigFieldRing_sizeEnumType = 0x0

	RegisterCh3ctrltrigFieldRingsizeShift = 6
	RegisterCh3ctrltrigFieldRingsizeMask  = 0x3c0
)

// GetRingsize Size of address wrap region. If 0, don't wrap. For values n > 0, only the lower n bits of the address will change. This wraps the address on a (1 << n) byte boundary, facilitating access to naturally-aligned ring buffers. Ring sizes between 2 and 32768 bytes are possible. This can apply to either read or write addresses, based on value of RING_SEL.
func (r *RegisterCh3ctrltrigType) GetRingsize() RegisterCh3ctrltrigFieldRing_sizeEnumType {
	return RegisterCh3ctrltrigFieldRing_sizeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh3ctrltrigFieldRingsizeMask) >> RegisterCh3ctrltrigFieldRingsizeShift)
}

// SetRingsize Size of address wrap region. If 0, don't wrap. For values n > 0, only the lower n bits of the address will change. This wraps the address on a (1 << n) byte boundary, facilitating access to naturally-aligned ring buffers. Ring sizes between 2 and 32768 bytes are possible. This can apply to either read or write addresses, based on value of RING_SEL.
func (r *RegisterCh3ctrltrigType) SetRingsize(value RegisterCh3ctrltrigFieldRing_sizeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffc3f)|(uint32(value)<<RegisterCh3ctrltrigFieldRingsizeShift))
}

const (
	RegisterCh3ctrltrigFieldRingselShift = 10
	RegisterCh3ctrltrigFieldRingselMask  = 0x400
)

// GetRingsel Select whether RING_SIZE applies to read or write addresses. If 0, read addresses are wrapped on a (1 << RING_SIZE) boundary. If 1, write addresses are wrapped.
func (r *RegisterCh3ctrltrigType) GetRingsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3ctrltrigFieldRingselMask) != 0
}

// SetRingsel Select whether RING_SIZE applies to read or write addresses. If 0, read addresses are wrapped on a (1 << RING_SIZE) boundary. If 1, write addresses are wrapped.
func (r *RegisterCh3ctrltrigType) SetRingsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffbff)|RegisterCh3ctrltrigFieldRingselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffbff)&^RegisterCh3ctrltrigFieldRingselMask)
	}
}

const (
	RegisterCh3ctrltrigFieldChaintoShift = 11
	RegisterCh3ctrltrigFieldChaintoMask  = 0x7800
)

// GetChainto When this channel completes, it will trigger the channel indicated by CHAIN_TO. Disable by setting CHAIN_TO = _(this channel)_.
func (r *RegisterCh3ctrltrigType) GetChainto() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh3ctrltrigFieldChaintoMask) >> RegisterCh3ctrltrigFieldChaintoShift)
}

// SetChainto When this channel completes, it will trigger the channel indicated by CHAIN_TO. Disable by setting CHAIN_TO = _(this channel)_.
func (r *RegisterCh3ctrltrigType) SetChainto(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xff87ff)|(uint32(value)<<RegisterCh3ctrltrigFieldChaintoShift))
}

type RegisterCh3ctrltrigFieldTreq_selEnumType uint8

const (
	// RegisterCh3ctrltrigFieldTreqselEnumPio0_tx0 Select PIO0's TX FIFO 0 as TREQ
	RegisterCh3ctrltrigFieldTreqselEnumPio0_tx0 RegisterCh3ctrltrigFieldTreq_selEnumType = 0x0

	// RegisterCh3ctrltrigFieldTreqselEnumPio0_tx1 Select PIO0's TX FIFO 1 as TREQ
	RegisterCh3ctrltrigFieldTreqselEnumPio0_tx1 RegisterCh3ctrltrigFieldTreq_selEnumType = 0x1

	// RegisterCh3ctrltrigFieldTreqselEnumPio0_tx2 Select PIO0's TX FIFO 2 as TREQ
	RegisterCh3ctrltrigFieldTreqselEnumPio0_tx2 RegisterCh3ctrltrigFieldTreq_selEnumType = 0x2

	// RegisterCh3ctrltrigFieldTreqselEnumPio0_tx3 Select PIO0's TX FIFO 3 as TREQ
	RegisterCh3ctrltrigFieldTreqselEnumPio0_tx3 RegisterCh3ctrltrigFieldTreq_selEnumType = 0x3

	// RegisterCh3ctrltrigFieldTreqselEnumPio0_rx0 Select PIO0's RX FIFO 0 as TREQ
	RegisterCh3ctrltrigFieldTreqselEnumPio0_rx0 RegisterCh3ctrltrigFieldTreq_selEnumType = 0x4

	// RegisterCh3ctrltrigFieldTreqselEnumPio0_rx1 Select PIO0's RX FIFO 1 as TREQ
	RegisterCh3ctrltrigFieldTreqselEnumPio0_rx1 RegisterCh3ctrltrigFieldTreq_selEnumType = 0x5

	// RegisterCh3ctrltrigFieldTreqselEnumPio0_rx2 Select PIO0's RX FIFO 2 as TREQ
	RegisterCh3ctrltrigFieldTreqselEnumPio0_rx2 RegisterCh3ctrltrigFieldTreq_selEnumType = 0x6

	// RegisterCh3ctrltrigFieldTreqselEnumPio0_rx3 Select PIO0's RX FIFO 3 as TREQ
	RegisterCh3ctrltrigFieldTreqselEnumPio0_rx3 RegisterCh3ctrltrigFieldTreq_selEnumType = 0x7

	// RegisterCh3ctrltrigFieldTreqselEnumPio1_tx0 Select PIO1's TX FIFO 0 as TREQ
	RegisterCh3ctrltrigFieldTreqselEnumPio1_tx0 RegisterCh3ctrltrigFieldTreq_selEnumType = 0x8

	// RegisterCh3ctrltrigFieldTreqselEnumPio1_tx1 Select PIO1's TX FIFO 1 as TREQ
	RegisterCh3ctrltrigFieldTreqselEnumPio1_tx1 RegisterCh3ctrltrigFieldTreq_selEnumType = 0x9

	// RegisterCh3ctrltrigFieldTreqselEnumPio1_tx2 Select PIO1's TX FIFO 2 as TREQ
	RegisterCh3ctrltrigFieldTreqselEnumPio1_tx2 RegisterCh3ctrltrigFieldTreq_selEnumType = 0xa

	// RegisterCh3ctrltrigFieldTreqselEnumPio1_tx3 Select PIO1's TX FIFO 3 as TREQ
	RegisterCh3ctrltrigFieldTreqselEnumPio1_tx3 RegisterCh3ctrltrigFieldTreq_selEnumType = 0xb

	// RegisterCh3ctrltrigFieldTreqselEnumPio1_rx0 Select PIO1's RX FIFO 0 as TREQ
	RegisterCh3ctrltrigFieldTreqselEnumPio1_rx0 RegisterCh3ctrltrigFieldTreq_selEnumType = 0xc

	// RegisterCh3ctrltrigFieldTreqselEnumPio1_rx1 Select PIO1's RX FIFO 1 as TREQ
	RegisterCh3ctrltrigFieldTreqselEnumPio1_rx1 RegisterCh3ctrltrigFieldTreq_selEnumType = 0xd

	// RegisterCh3ctrltrigFieldTreqselEnumPio1_rx2 Select PIO1's RX FIFO 2 as TREQ
	RegisterCh3ctrltrigFieldTreqselEnumPio1_rx2 RegisterCh3ctrltrigFieldTreq_selEnumType = 0xe

	// RegisterCh3ctrltrigFieldTreqselEnumPio1_rx3 Select PIO1's RX FIFO 3 as TREQ
	RegisterCh3ctrltrigFieldTreqselEnumPio1_rx3 RegisterCh3ctrltrigFieldTreq_selEnumType = 0xf

	// RegisterCh3ctrltrigFieldTreqselEnumSpi0_tx Select SPI0's TX FIFO as TREQ
	RegisterCh3ctrltrigFieldTreqselEnumSpi0_tx RegisterCh3ctrltrigFieldTreq_selEnumType = 0x10

	// RegisterCh3ctrltrigFieldTreqselEnumSpi0_rx Select SPI0's RX FIFO as TREQ
	RegisterCh3ctrltrigFieldTreqselEnumSpi0_rx RegisterCh3ctrltrigFieldTreq_selEnumType = 0x11

	// RegisterCh3ctrltrigFieldTreqselEnumSpi1_tx Select SPI1's TX FIFO as TREQ
	RegisterCh3ctrltrigFieldTreqselEnumSpi1_tx RegisterCh3ctrltrigFieldTreq_selEnumType = 0x12

	// RegisterCh3ctrltrigFieldTreqselEnumSpi1_rx Select SPI1's RX FIFO as TREQ
	RegisterCh3ctrltrigFieldTreqselEnumSpi1_rx RegisterCh3ctrltrigFieldTreq_selEnumType = 0x13

	// RegisterCh3ctrltrigFieldTreqselEnumUart0_tx Select UART0's TX FIFO as TREQ
	RegisterCh3ctrltrigFieldTreqselEnumUart0_tx RegisterCh3ctrltrigFieldTreq_selEnumType = 0x14

	// RegisterCh3ctrltrigFieldTreqselEnumUart0_rx Select UART0's RX FIFO as TREQ
	RegisterCh3ctrltrigFieldTreqselEnumUart0_rx RegisterCh3ctrltrigFieldTreq_selEnumType = 0x15

	// RegisterCh3ctrltrigFieldTreqselEnumUart1_tx Select UART1's TX FIFO as TREQ
	RegisterCh3ctrltrigFieldTreqselEnumUart1_tx RegisterCh3ctrltrigFieldTreq_selEnumType = 0x16

	// RegisterCh3ctrltrigFieldTreqselEnumUart1_rx Select UART1's RX FIFO as TREQ
	RegisterCh3ctrltrigFieldTreqselEnumUart1_rx RegisterCh3ctrltrigFieldTreq_selEnumType = 0x17

	// RegisterCh3ctrltrigFieldTreqselEnumPwm_wrap0 Select PWM Counter 0's Wrap Value as TREQ
	RegisterCh3ctrltrigFieldTreqselEnumPwm_wrap0 RegisterCh3ctrltrigFieldTreq_selEnumType = 0x18

	// RegisterCh3ctrltrigFieldTreqselEnumPwm_wrap1 Select PWM Counter 1's Wrap Value as TREQ
	RegisterCh3ctrltrigFieldTreqselEnumPwm_wrap1 RegisterCh3ctrltrigFieldTreq_selEnumType = 0x19

	// RegisterCh3ctrltrigFieldTreqselEnumPwm_wrap2 Select PWM Counter 2's Wrap Value as TREQ
	RegisterCh3ctrltrigFieldTreqselEnumPwm_wrap2 RegisterCh3ctrltrigFieldTreq_selEnumType = 0x1a

	// RegisterCh3ctrltrigFieldTreqselEnumPwm_wrap3 Select PWM Counter 3's Wrap Value as TREQ
	RegisterCh3ctrltrigFieldTreqselEnumPwm_wrap3 RegisterCh3ctrltrigFieldTreq_selEnumType = 0x1b

	// RegisterCh3ctrltrigFieldTreqselEnumPwm_wrap4 Select PWM Counter 4's Wrap Value as TREQ
	RegisterCh3ctrltrigFieldTreqselEnumPwm_wrap4 RegisterCh3ctrltrigFieldTreq_selEnumType = 0x1c

	// RegisterCh3ctrltrigFieldTreqselEnumPwm_wrap5 Select PWM Counter 5's Wrap Value as TREQ
	RegisterCh3ctrltrigFieldTreqselEnumPwm_wrap5 RegisterCh3ctrltrigFieldTreq_selEnumType = 0x1d

	// RegisterCh3ctrltrigFieldTreqselEnumPwm_wrap6 Select PWM Counter 6's Wrap Value as TREQ
	RegisterCh3ctrltrigFieldTreqselEnumPwm_wrap6 RegisterCh3ctrltrigFieldTreq_selEnumType = 0x1e

	// RegisterCh3ctrltrigFieldTreqselEnumPwm_wrap7 Select PWM Counter 7's Wrap Value as TREQ
	RegisterCh3ctrltrigFieldTreqselEnumPwm_wrap7 RegisterCh3ctrltrigFieldTreq_selEnumType = 0x1f

	// RegisterCh3ctrltrigFieldTreqselEnumI2c0_tx Select I2C0's TX FIFO as TREQ
	RegisterCh3ctrltrigFieldTreqselEnumI2c0_tx RegisterCh3ctrltrigFieldTreq_selEnumType = 0x20

	// RegisterCh3ctrltrigFieldTreqselEnumI2c0_rx Select I2C0's RX FIFO as TREQ
	RegisterCh3ctrltrigFieldTreqselEnumI2c0_rx RegisterCh3ctrltrigFieldTreq_selEnumType = 0x21

	// RegisterCh3ctrltrigFieldTreqselEnumI2c1_tx Select I2C1's TX FIFO as TREQ
	RegisterCh3ctrltrigFieldTreqselEnumI2c1_tx RegisterCh3ctrltrigFieldTreq_selEnumType = 0x22

	// RegisterCh3ctrltrigFieldTreqselEnumI2c1_rx Select I2C1's RX FIFO as TREQ
	RegisterCh3ctrltrigFieldTreqselEnumI2c1_rx RegisterCh3ctrltrigFieldTreq_selEnumType = 0x23

	// RegisterCh3ctrltrigFieldTreqselEnumAdc Select the ADC as TREQ
	RegisterCh3ctrltrigFieldTreqselEnumAdc RegisterCh3ctrltrigFieldTreq_selEnumType = 0x24

	// RegisterCh3ctrltrigFieldTreqselEnumXip_stream Select the XIP Streaming FIFO as TREQ
	RegisterCh3ctrltrigFieldTreqselEnumXip_stream RegisterCh3ctrltrigFieldTreq_selEnumType = 0x25

	// RegisterCh3ctrltrigFieldTreqselEnumXip_ssitx Select the XIP SSI TX FIFO as TREQ
	RegisterCh3ctrltrigFieldTreqselEnumXip_ssitx RegisterCh3ctrltrigFieldTreq_selEnumType = 0x26

	// RegisterCh3ctrltrigFieldTreqselEnumXip_ssirx Select the XIP SSI RX FIFO as TREQ
	RegisterCh3ctrltrigFieldTreqselEnumXip_ssirx RegisterCh3ctrltrigFieldTreq_selEnumType = 0x27

	// RegisterCh3ctrltrigFieldTreqselEnumTimer0 Select Timer 0 as TREQ
	RegisterCh3ctrltrigFieldTreqselEnumTimer0 RegisterCh3ctrltrigFieldTreq_selEnumType = 0x3b

	// RegisterCh3ctrltrigFieldTreqselEnumTimer1 Select Timer 1 as TREQ
	RegisterCh3ctrltrigFieldTreqselEnumTimer1 RegisterCh3ctrltrigFieldTreq_selEnumType = 0x3c

	// RegisterCh3ctrltrigFieldTreqselEnumTimer2 Select Timer 2 as TREQ (Optional)
	RegisterCh3ctrltrigFieldTreqselEnumTimer2 RegisterCh3ctrltrigFieldTreq_selEnumType = 0x3d

	// RegisterCh3ctrltrigFieldTreqselEnumTimer3 Select Timer 3 as TREQ (Optional)
	RegisterCh3ctrltrigFieldTreqselEnumTimer3 RegisterCh3ctrltrigFieldTreq_selEnumType = 0x3e

	// RegisterCh3ctrltrigFieldTreqselEnumPermanent Permanent request, for unpaced transfers.
	RegisterCh3ctrltrigFieldTreqselEnumPermanent RegisterCh3ctrltrigFieldTreq_selEnumType = 0x3f

	RegisterCh3ctrltrigFieldTreqselShift = 15
	RegisterCh3ctrltrigFieldTreqselMask  = 0x1f8000
)

// GetTreqsel Select a Transfer Request signal. The channel uses the transfer request signal to pace its data transfer rate. Sources for TREQ signals are internal (TIMERS) or external (DREQ, a Data Request from the system). 0x0 to 0x3a -> select DREQ n as TREQ
func (r *RegisterCh3ctrltrigType) GetTreqsel() RegisterCh3ctrltrigFieldTreq_selEnumType {
	return RegisterCh3ctrltrigFieldTreq_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh3ctrltrigFieldTreqselMask) >> RegisterCh3ctrltrigFieldTreqselShift)
}

// SetTreqsel Select a Transfer Request signal. The channel uses the transfer request signal to pace its data transfer rate. Sources for TREQ signals are internal (TIMERS) or external (DREQ, a Data Request from the system). 0x0 to 0x3a -> select DREQ n as TREQ
func (r *RegisterCh3ctrltrigType) SetTreqsel(value RegisterCh3ctrltrigFieldTreq_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xe07fff)|(uint32(value)<<RegisterCh3ctrltrigFieldTreqselShift))
}

const (
	RegisterCh3ctrltrigFieldIrqquietShift = 21
	RegisterCh3ctrltrigFieldIrqquietMask  = 0x200000
)

// GetIrqquiet In QUIET mode, the channel does not generate IRQs at the end of every transfer block. Instead, an IRQ is raised when NULL is written to a trigger register, indicating the end of a control block chain. This reduces the number of interrupts to be serviced by the CPU when transferring a DMA chain of many small control blocks.
func (r *RegisterCh3ctrltrigType) GetIrqquiet() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3ctrltrigFieldIrqquietMask) != 0
}

// SetIrqquiet In QUIET mode, the channel does not generate IRQs at the end of every transfer block. Instead, an IRQ is raised when NULL is written to a trigger register, indicating the end of a control block chain. This reduces the number of interrupts to be serviced by the CPU when transferring a DMA chain of many small control blocks.
func (r *RegisterCh3ctrltrigType) SetIrqquiet(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdfffff)|RegisterCh3ctrltrigFieldIrqquietMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdfffff)&^RegisterCh3ctrltrigFieldIrqquietMask)
	}
}

const (
	RegisterCh3ctrltrigFieldBswapShift = 22
	RegisterCh3ctrltrigFieldBswapMask  = 0x400000
)

// GetBswap Apply byte-swap transformation to DMA data. For byte data, this has no effect. For halfword data, the two bytes of each halfword are swapped. For word data, the four bytes of each word are swapped to reverse order.
func (r *RegisterCh3ctrltrigType) GetBswap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3ctrltrigFieldBswapMask) != 0
}

// SetBswap Apply byte-swap transformation to DMA data. For byte data, this has no effect. For halfword data, the two bytes of each halfword are swapped. For word data, the four bytes of each word are swapped to reverse order.
func (r *RegisterCh3ctrltrigType) SetBswap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbfffff)|RegisterCh3ctrltrigFieldBswapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbfffff)&^RegisterCh3ctrltrigFieldBswapMask)
	}
}

const (
	RegisterCh3ctrltrigFieldSniffenShift = 23
	RegisterCh3ctrltrigFieldSniffenMask  = 0x800000
)

// GetSniffen If 1, this channel's data transfers are visible to the sniff hardware, and each transfer will advance the state of the checksum. This only applies if the sniff hardware is enabled, and has this channel selected. This allows checksum to be enabled or disabled on a per-control- block basis.
func (r *RegisterCh3ctrltrigType) GetSniffen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3ctrltrigFieldSniffenMask) != 0
}

// SetSniffen If 1, this channel's data transfers are visible to the sniff hardware, and each transfer will advance the state of the checksum. This only applies if the sniff hardware is enabled, and has this channel selected. This allows checksum to be enabled or disabled on a per-control- block basis.
func (r *RegisterCh3ctrltrigType) SetSniffen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fffff)|RegisterCh3ctrltrigFieldSniffenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fffff)&^RegisterCh3ctrltrigFieldSniffenMask)
	}
}

const (
	RegisterCh3ctrltrigFieldBusyShift = 24
	RegisterCh3ctrltrigFieldBusyMask  = 0x1000000
)

// GetBusy This flag goes high when the channel starts a new transfer sequence, and low when the last transfer of that sequence completes. Clearing EN while BUSY is high pauses the channel, and BUSY will stay high while paused. To terminate a sequence early (and clear the BUSY flag), see CHAN_ABORT.
func (r *RegisterCh3ctrltrigType) GetBusy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3ctrltrigFieldBusyMask) != 0
}

const (
	RegisterCh3ctrltrigFieldWriteerrorShift = 29
	RegisterCh3ctrltrigFieldWriteerrorMask  = 0x20000000
)

// GetWriteerror If 1, the channel received a write bus error. Write one to clear. WRITE_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 5 transfers later)
func (r *RegisterCh3ctrltrigType) GetWriteerror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3ctrltrigFieldWriteerrorMask) != 0
}

// ClearWriteerror If 1, the channel received a write bus error. Write one to clear. WRITE_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 5 transfers later)
//
// ClearWriteerror clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCh3ctrltrigType) ClearWriteerror() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)|RegisterCh3ctrltrigFieldWriteerrorMask)
}

const (
	RegisterCh3ctrltrigFieldReaderrorShift = 30
	RegisterCh3ctrltrigFieldReaderrorMask  = 0x40000000
)

// GetReaderror If 1, the channel received a read bus error. Write one to clear. READ_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 3 transfers later)
func (r *RegisterCh3ctrltrigType) GetReaderror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3ctrltrigFieldReaderrorMask) != 0
}

// ClearReaderror If 1, the channel received a read bus error. Write one to clear. READ_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 3 transfers later)
//
// ClearReaderror clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCh3ctrltrigType) ClearReaderror() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)|RegisterCh3ctrltrigFieldReaderrorMask)
}

const (
	RegisterCh3ctrltrigFieldAhberrorShift = 31
	RegisterCh3ctrltrigFieldAhberrorMask  = 0x80000000
)

// GetAhberror Logical OR of the READ_ERROR and WRITE_ERROR flags. The channel halts when it encounters any bus error, and always raises its channel IRQ flag.
func (r *RegisterCh3ctrltrigType) GetAhberror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3ctrltrigFieldAhberrorMask) != 0
}

// RegisterCh3al1ctrlType Alias for channel 3 CTRL register
type RegisterCh3al1ctrlType uint32

func (r *RegisterCh3al1ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh3al1ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh3al1ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh3al1ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh3al1ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh3al1ctrlFieldCh3al1ctrlShift = 0
	RegisterCh3al1ctrlFieldCh3al1ctrlMask  = 0xffffffff
)

func (r *RegisterCh3al1ctrlType) GetCh3al1ctrl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh3al1ctrlFieldCh3al1ctrlMask) >> RegisterCh3al1ctrlFieldCh3al1ctrlShift)
}

func (r *RegisterCh3al1ctrlType) SetCh3al1ctrl(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh3al1ctrlFieldCh3al1ctrlMask)|(uint32(value)<<RegisterCh3al1ctrlFieldCh3al1ctrlShift))
}

// RegisterCh3al1readaddrType Alias for channel 3 READ_ADDR register
type RegisterCh3al1readaddrType uint32

func (r *RegisterCh3al1readaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh3al1readaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh3al1readaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh3al1readaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh3al1readaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh3al1readaddrFieldCh3al1readaddrShift = 0
	RegisterCh3al1readaddrFieldCh3al1readaddrMask  = 0xffffffff
)

func (r *RegisterCh3al1readaddrType) GetCh3al1readaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh3al1readaddrFieldCh3al1readaddrMask) >> RegisterCh3al1readaddrFieldCh3al1readaddrShift)
}

func (r *RegisterCh3al1readaddrType) SetCh3al1readaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh3al1readaddrFieldCh3al1readaddrMask)|(uint32(value)<<RegisterCh3al1readaddrFieldCh3al1readaddrShift))
}

// RegisterCh3al1writeaddrType Alias for channel 3 WRITE_ADDR register
type RegisterCh3al1writeaddrType uint32

func (r *RegisterCh3al1writeaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh3al1writeaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh3al1writeaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh3al1writeaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh3al1writeaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh3al1writeaddrFieldCh3al1writeaddrShift = 0
	RegisterCh3al1writeaddrFieldCh3al1writeaddrMask  = 0xffffffff
)

func (r *RegisterCh3al1writeaddrType) GetCh3al1writeaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh3al1writeaddrFieldCh3al1writeaddrMask) >> RegisterCh3al1writeaddrFieldCh3al1writeaddrShift)
}

func (r *RegisterCh3al1writeaddrType) SetCh3al1writeaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh3al1writeaddrFieldCh3al1writeaddrMask)|(uint32(value)<<RegisterCh3al1writeaddrFieldCh3al1writeaddrShift))
}

// RegisterCh3al1transcounttrigType Alias for channel 3 TRANS_COUNT register This is a trigger register (0xc). Writing a nonzero value will reload the channel counter and start the channel.
type RegisterCh3al1transcounttrigType uint32

func (r *RegisterCh3al1transcounttrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh3al1transcounttrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh3al1transcounttrigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh3al1transcounttrigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh3al1transcounttrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh3al1transcounttrigFieldCh3al1transcounttrigShift = 0
	RegisterCh3al1transcounttrigFieldCh3al1transcounttrigMask  = 0xffffffff
)

func (r *RegisterCh3al1transcounttrigType) GetCh3al1transcounttrig() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh3al1transcounttrigFieldCh3al1transcounttrigMask) >> RegisterCh3al1transcounttrigFieldCh3al1transcounttrigShift)
}

func (r *RegisterCh3al1transcounttrigType) SetCh3al1transcounttrig(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh3al1transcounttrigFieldCh3al1transcounttrigMask)|(uint32(value)<<RegisterCh3al1transcounttrigFieldCh3al1transcounttrigShift))
}

// RegisterCh3al2ctrlType Alias for channel 3 CTRL register
type RegisterCh3al2ctrlType uint32

func (r *RegisterCh3al2ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh3al2ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh3al2ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh3al2ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh3al2ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh3al2ctrlFieldCh3al2ctrlShift = 0
	RegisterCh3al2ctrlFieldCh3al2ctrlMask  = 0xffffffff
)

func (r *RegisterCh3al2ctrlType) GetCh3al2ctrl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh3al2ctrlFieldCh3al2ctrlMask) >> RegisterCh3al2ctrlFieldCh3al2ctrlShift)
}

func (r *RegisterCh3al2ctrlType) SetCh3al2ctrl(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh3al2ctrlFieldCh3al2ctrlMask)|(uint32(value)<<RegisterCh3al2ctrlFieldCh3al2ctrlShift))
}

// RegisterCh3al2transcountType Alias for channel 3 TRANS_COUNT register
type RegisterCh3al2transcountType uint32

func (r *RegisterCh3al2transcountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh3al2transcountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh3al2transcountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh3al2transcountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh3al2transcountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh3al2transcountFieldCh3al2transcountShift = 0
	RegisterCh3al2transcountFieldCh3al2transcountMask  = 0xffffffff
)

func (r *RegisterCh3al2transcountType) GetCh3al2transcount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh3al2transcountFieldCh3al2transcountMask) >> RegisterCh3al2transcountFieldCh3al2transcountShift)
}

func (r *RegisterCh3al2transcountType) SetCh3al2transcount(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh3al2transcountFieldCh3al2transcountMask)|(uint32(value)<<RegisterCh3al2transcountFieldCh3al2transcountShift))
}

// RegisterCh3al2readaddrType Alias for channel 3 READ_ADDR register
type RegisterCh3al2readaddrType uint32

func (r *RegisterCh3al2readaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh3al2readaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh3al2readaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh3al2readaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh3al2readaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh3al2readaddrFieldCh3al2readaddrShift = 0
	RegisterCh3al2readaddrFieldCh3al2readaddrMask  = 0xffffffff
)

func (r *RegisterCh3al2readaddrType) GetCh3al2readaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh3al2readaddrFieldCh3al2readaddrMask) >> RegisterCh3al2readaddrFieldCh3al2readaddrShift)
}

func (r *RegisterCh3al2readaddrType) SetCh3al2readaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh3al2readaddrFieldCh3al2readaddrMask)|(uint32(value)<<RegisterCh3al2readaddrFieldCh3al2readaddrShift))
}

// RegisterCh3al2writeaddrtrigType Alias for channel 3 WRITE_ADDR register This is a trigger register (0xc). Writing a nonzero value will reload the channel counter and start the channel.
type RegisterCh3al2writeaddrtrigType uint32

func (r *RegisterCh3al2writeaddrtrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh3al2writeaddrtrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh3al2writeaddrtrigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh3al2writeaddrtrigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh3al2writeaddrtrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh3al2writeaddrtrigFieldCh3al2writeaddrtrigShift = 0
	RegisterCh3al2writeaddrtrigFieldCh3al2writeaddrtrigMask  = 0xffffffff
)

func (r *RegisterCh3al2writeaddrtrigType) GetCh3al2writeaddrtrig() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh3al2writeaddrtrigFieldCh3al2writeaddrtrigMask) >> RegisterCh3al2writeaddrtrigFieldCh3al2writeaddrtrigShift)
}

func (r *RegisterCh3al2writeaddrtrigType) SetCh3al2writeaddrtrig(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh3al2writeaddrtrigFieldCh3al2writeaddrtrigMask)|(uint32(value)<<RegisterCh3al2writeaddrtrigFieldCh3al2writeaddrtrigShift))
}

// RegisterCh3al3ctrlType Alias for channel 3 CTRL register
type RegisterCh3al3ctrlType uint32

func (r *RegisterCh3al3ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh3al3ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh3al3ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh3al3ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh3al3ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh3al3ctrlFieldCh3al3ctrlShift = 0
	RegisterCh3al3ctrlFieldCh3al3ctrlMask  = 0xffffffff
)

func (r *RegisterCh3al3ctrlType) GetCh3al3ctrl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh3al3ctrlFieldCh3al3ctrlMask) >> RegisterCh3al3ctrlFieldCh3al3ctrlShift)
}

func (r *RegisterCh3al3ctrlType) SetCh3al3ctrl(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh3al3ctrlFieldCh3al3ctrlMask)|(uint32(value)<<RegisterCh3al3ctrlFieldCh3al3ctrlShift))
}

// RegisterCh3al3writeaddrType Alias for channel 3 WRITE_ADDR register
type RegisterCh3al3writeaddrType uint32

func (r *RegisterCh3al3writeaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh3al3writeaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh3al3writeaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh3al3writeaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh3al3writeaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh3al3writeaddrFieldCh3al3writeaddrShift = 0
	RegisterCh3al3writeaddrFieldCh3al3writeaddrMask  = 0xffffffff
)

func (r *RegisterCh3al3writeaddrType) GetCh3al3writeaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh3al3writeaddrFieldCh3al3writeaddrMask) >> RegisterCh3al3writeaddrFieldCh3al3writeaddrShift)
}

func (r *RegisterCh3al3writeaddrType) SetCh3al3writeaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh3al3writeaddrFieldCh3al3writeaddrMask)|(uint32(value)<<RegisterCh3al3writeaddrFieldCh3al3writeaddrShift))
}

// RegisterCh3al3transcountType Alias for channel 3 TRANS_COUNT register
type RegisterCh3al3transcountType uint32

func (r *RegisterCh3al3transcountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh3al3transcountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh3al3transcountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh3al3transcountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh3al3transcountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh3al3transcountFieldCh3al3transcountShift = 0
	RegisterCh3al3transcountFieldCh3al3transcountMask  = 0xffffffff
)

func (r *RegisterCh3al3transcountType) GetCh3al3transcount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh3al3transcountFieldCh3al3transcountMask) >> RegisterCh3al3transcountFieldCh3al3transcountShift)
}

func (r *RegisterCh3al3transcountType) SetCh3al3transcount(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh3al3transcountFieldCh3al3transcountMask)|(uint32(value)<<RegisterCh3al3transcountFieldCh3al3transcountShift))
}

// RegisterCh3al3readaddrtrigType Alias for channel 3 READ_ADDR register This is a trigger register (0xc). Writing a nonzero value will reload the channel counter and start the channel.
type RegisterCh3al3readaddrtrigType uint32

func (r *RegisterCh3al3readaddrtrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh3al3readaddrtrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh3al3readaddrtrigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh3al3readaddrtrigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh3al3readaddrtrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh3al3readaddrtrigFieldCh3al3readaddrtrigShift = 0
	RegisterCh3al3readaddrtrigFieldCh3al3readaddrtrigMask  = 0xffffffff
)

func (r *RegisterCh3al3readaddrtrigType) GetCh3al3readaddrtrig() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh3al3readaddrtrigFieldCh3al3readaddrtrigMask) >> RegisterCh3al3readaddrtrigFieldCh3al3readaddrtrigShift)
}

func (r *RegisterCh3al3readaddrtrigType) SetCh3al3readaddrtrig(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh3al3readaddrtrigFieldCh3al3readaddrtrigMask)|(uint32(value)<<RegisterCh3al3readaddrtrigFieldCh3al3readaddrtrigShift))
}

// RegisterCh4readaddrType DMA Channel 4 Read Address pointer
type RegisterCh4readaddrType uint32

func (r *RegisterCh4readaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh4readaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh4readaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh4readaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh4readaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh4readaddrFieldCh4readaddrShift = 0
	RegisterCh4readaddrFieldCh4readaddrMask  = 0xffffffff
)

// GetCh4readaddr This register updates automatically each time a read completes. The current value is the next address to be read by this channel.
func (r *RegisterCh4readaddrType) GetCh4readaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh4readaddrFieldCh4readaddrMask) >> RegisterCh4readaddrFieldCh4readaddrShift)
}

// SetCh4readaddr This register updates automatically each time a read completes. The current value is the next address to be read by this channel.
func (r *RegisterCh4readaddrType) SetCh4readaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh4readaddrFieldCh4readaddrMask)|(uint32(value)<<RegisterCh4readaddrFieldCh4readaddrShift))
}

// RegisterCh4writeaddrType DMA Channel 4 Write Address pointer
type RegisterCh4writeaddrType uint32

func (r *RegisterCh4writeaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh4writeaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh4writeaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh4writeaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh4writeaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh4writeaddrFieldCh4writeaddrShift = 0
	RegisterCh4writeaddrFieldCh4writeaddrMask  = 0xffffffff
)

// GetCh4writeaddr This register updates automatically each time a write completes. The current value is the next address to be written by this channel.
func (r *RegisterCh4writeaddrType) GetCh4writeaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh4writeaddrFieldCh4writeaddrMask) >> RegisterCh4writeaddrFieldCh4writeaddrShift)
}

// SetCh4writeaddr This register updates automatically each time a write completes. The current value is the next address to be written by this channel.
func (r *RegisterCh4writeaddrType) SetCh4writeaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh4writeaddrFieldCh4writeaddrMask)|(uint32(value)<<RegisterCh4writeaddrFieldCh4writeaddrShift))
}

// RegisterCh4transcountType DMA Channel 4 Transfer Count
type RegisterCh4transcountType uint32

func (r *RegisterCh4transcountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh4transcountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh4transcountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh4transcountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh4transcountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh4transcountFieldCh4transcountShift = 0
	RegisterCh4transcountFieldCh4transcountMask  = 0xffffffff
)

// GetCh4transcount Program the number of bus transfers a channel will perform before halting. Note that, if transfers are larger than one byte in size, this is not equal to the number of bytes transferred (see CTRL_DATA_SIZE). When the channel is active, reading this register shows the number of transfers remaining, updating automatically each time a write transfer completes. Writing this register sets the RELOAD value for the transfer counter. Each time this channel is triggered, the RELOAD value is copied into the live transfer counter. The channel can be started multiple times, and will perform the same number of transfers each time, as programmed by most recent write. The RELOAD value can be observed at CHx_DBG_TCR. If TRANS_COUNT is used as a trigger, the written value is used immediately as the length of the new transfer sequence, as well as being written to RELOAD.
func (r *RegisterCh4transcountType) GetCh4transcount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh4transcountFieldCh4transcountMask) >> RegisterCh4transcountFieldCh4transcountShift)
}

// SetCh4transcount Program the number of bus transfers a channel will perform before halting. Note that, if transfers are larger than one byte in size, this is not equal to the number of bytes transferred (see CTRL_DATA_SIZE). When the channel is active, reading this register shows the number of transfers remaining, updating automatically each time a write transfer completes. Writing this register sets the RELOAD value for the transfer counter. Each time this channel is triggered, the RELOAD value is copied into the live transfer counter. The channel can be started multiple times, and will perform the same number of transfers each time, as programmed by most recent write. The RELOAD value can be observed at CHx_DBG_TCR. If TRANS_COUNT is used as a trigger, the written value is used immediately as the length of the new transfer sequence, as well as being written to RELOAD.
func (r *RegisterCh4transcountType) SetCh4transcount(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh4transcountFieldCh4transcountMask)|(uint32(value)<<RegisterCh4transcountFieldCh4transcountShift))
}

// RegisterCh4ctrltrigType DMA Channel 4 Control and Status
type RegisterCh4ctrltrigType uint32

func (r *RegisterCh4ctrltrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh4ctrltrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCh4ctrltrigType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCh4ctrltrigType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)&^mask)
}

func (r *RegisterCh4ctrltrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh4ctrltrigFieldEnShift = 0
	RegisterCh4ctrltrigFieldEnMask  = 0x1
)

// GetEn DMA Channel Enable. When 1, the channel will respond to triggering events, which will cause it to become BUSY and start transferring data. When 0, the channel will ignore triggers, stop issuing transfers, and pause the current transfer sequence (i.e. BUSY will remain high if already high)
func (r *RegisterCh4ctrltrigType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh4ctrltrigFieldEnMask) != 0
}

// SetEn DMA Channel Enable. When 1, the channel will respond to triggering events, which will cause it to become BUSY and start transferring data. When 0, the channel will ignore triggers, stop issuing transfers, and pause the current transfer sequence (i.e. BUSY will remain high if already high)
func (r *RegisterCh4ctrltrigType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffe)|RegisterCh4ctrltrigFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffe)&^RegisterCh4ctrltrigFieldEnMask)
	}
}

const (
	RegisterCh4ctrltrigFieldHighpriorityShift = 1
	RegisterCh4ctrltrigFieldHighpriorityMask  = 0x2
)

// GetHighpriority HIGH_PRIORITY gives a channel preferential treatment in issue scheduling: in each scheduling round, all high priority channels are considered first, and then only a single low priority channel, before returning to the high priority channels. This only affects the order in which the DMA schedules channels. The DMA's bus priority is not changed. If the DMA is not saturated then a low priority channel will see no loss of throughput.
func (r *RegisterCh4ctrltrigType) GetHighpriority() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh4ctrltrigFieldHighpriorityMask) != 0
}

// SetHighpriority HIGH_PRIORITY gives a channel preferential treatment in issue scheduling: in each scheduling round, all high priority channels are considered first, and then only a single low priority channel, before returning to the high priority channels. This only affects the order in which the DMA schedules channels. The DMA's bus priority is not changed. If the DMA is not saturated then a low priority channel will see no loss of throughput.
func (r *RegisterCh4ctrltrigType) SetHighpriority(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffd)|RegisterCh4ctrltrigFieldHighpriorityMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffd)&^RegisterCh4ctrltrigFieldHighpriorityMask)
	}
}

type RegisterCh4ctrltrigFieldData_sizeEnumType uint8

const (
	RegisterCh4ctrltrigFieldDatasizeEnumSize_byte     RegisterCh4ctrltrigFieldData_sizeEnumType = 0x0
	RegisterCh4ctrltrigFieldDatasizeEnumSize_halfword RegisterCh4ctrltrigFieldData_sizeEnumType = 0x1
	RegisterCh4ctrltrigFieldDatasizeEnumSize_word     RegisterCh4ctrltrigFieldData_sizeEnumType = 0x2

	RegisterCh4ctrltrigFieldDatasizeShift = 2
	RegisterCh4ctrltrigFieldDatasizeMask  = 0xc
)

// GetDatasize Set the size of each bus transfer (byte/halfword/word). READ_ADDR and WRITE_ADDR advance by this amount (1/2/4 bytes) with each transfer.
func (r *RegisterCh4ctrltrigType) GetDatasize() RegisterCh4ctrltrigFieldData_sizeEnumType {
	return RegisterCh4ctrltrigFieldData_sizeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh4ctrltrigFieldDatasizeMask) >> RegisterCh4ctrltrigFieldDatasizeShift)
}

// SetDatasize Set the size of each bus transfer (byte/halfword/word). READ_ADDR and WRITE_ADDR advance by this amount (1/2/4 bytes) with each transfer.
func (r *RegisterCh4ctrltrigType) SetDatasize(value RegisterCh4ctrltrigFieldData_sizeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffff3)|(uint32(value)<<RegisterCh4ctrltrigFieldDatasizeShift))
}

const (
	RegisterCh4ctrltrigFieldIncrreadShift = 4
	RegisterCh4ctrltrigFieldIncrreadMask  = 0x10
)

// GetIncrread If 1, the read address increments with each transfer. If 0, each read is directed to the same, initial address. Generally this should be disabled for peripheral-to-memory transfers.
func (r *RegisterCh4ctrltrigType) GetIncrread() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh4ctrltrigFieldIncrreadMask) != 0
}

// SetIncrread If 1, the read address increments with each transfer. If 0, each read is directed to the same, initial address. Generally this should be disabled for peripheral-to-memory transfers.
func (r *RegisterCh4ctrltrigType) SetIncrread(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffef)|RegisterCh4ctrltrigFieldIncrreadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffef)&^RegisterCh4ctrltrigFieldIncrreadMask)
	}
}

const (
	RegisterCh4ctrltrigFieldIncrwriteShift = 5
	RegisterCh4ctrltrigFieldIncrwriteMask  = 0x20
)

// GetIncrwrite If 1, the write address increments with each transfer. If 0, each write is directed to the same, initial address. Generally this should be disabled for memory-to-peripheral transfers.
func (r *RegisterCh4ctrltrigType) GetIncrwrite() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh4ctrltrigFieldIncrwriteMask) != 0
}

// SetIncrwrite If 1, the write address increments with each transfer. If 0, each write is directed to the same, initial address. Generally this should be disabled for memory-to-peripheral transfers.
func (r *RegisterCh4ctrltrigType) SetIncrwrite(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffdf)|RegisterCh4ctrltrigFieldIncrwriteMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffdf)&^RegisterCh4ctrltrigFieldIncrwriteMask)
	}
}

type RegisterCh4ctrltrigFieldRing_sizeEnumType uint8

const (
	RegisterCh4ctrltrigFieldRingsizeEnumRing_none RegisterCh4ctrltrigFieldRing_sizeEnumType = 0x0

	RegisterCh4ctrltrigFieldRingsizeShift = 6
	RegisterCh4ctrltrigFieldRingsizeMask  = 0x3c0
)

// GetRingsize Size of address wrap region. If 0, don't wrap. For values n > 0, only the lower n bits of the address will change. This wraps the address on a (1 << n) byte boundary, facilitating access to naturally-aligned ring buffers. Ring sizes between 2 and 32768 bytes are possible. This can apply to either read or write addresses, based on value of RING_SEL.
func (r *RegisterCh4ctrltrigType) GetRingsize() RegisterCh4ctrltrigFieldRing_sizeEnumType {
	return RegisterCh4ctrltrigFieldRing_sizeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh4ctrltrigFieldRingsizeMask) >> RegisterCh4ctrltrigFieldRingsizeShift)
}

// SetRingsize Size of address wrap region. If 0, don't wrap. For values n > 0, only the lower n bits of the address will change. This wraps the address on a (1 << n) byte boundary, facilitating access to naturally-aligned ring buffers. Ring sizes between 2 and 32768 bytes are possible. This can apply to either read or write addresses, based on value of RING_SEL.
func (r *RegisterCh4ctrltrigType) SetRingsize(value RegisterCh4ctrltrigFieldRing_sizeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffc3f)|(uint32(value)<<RegisterCh4ctrltrigFieldRingsizeShift))
}

const (
	RegisterCh4ctrltrigFieldRingselShift = 10
	RegisterCh4ctrltrigFieldRingselMask  = 0x400
)

// GetRingsel Select whether RING_SIZE applies to read or write addresses. If 0, read addresses are wrapped on a (1 << RING_SIZE) boundary. If 1, write addresses are wrapped.
func (r *RegisterCh4ctrltrigType) GetRingsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh4ctrltrigFieldRingselMask) != 0
}

// SetRingsel Select whether RING_SIZE applies to read or write addresses. If 0, read addresses are wrapped on a (1 << RING_SIZE) boundary. If 1, write addresses are wrapped.
func (r *RegisterCh4ctrltrigType) SetRingsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffbff)|RegisterCh4ctrltrigFieldRingselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffbff)&^RegisterCh4ctrltrigFieldRingselMask)
	}
}

const (
	RegisterCh4ctrltrigFieldChaintoShift = 11
	RegisterCh4ctrltrigFieldChaintoMask  = 0x7800
)

// GetChainto When this channel completes, it will trigger the channel indicated by CHAIN_TO. Disable by setting CHAIN_TO = _(this channel)_.
func (r *RegisterCh4ctrltrigType) GetChainto() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh4ctrltrigFieldChaintoMask) >> RegisterCh4ctrltrigFieldChaintoShift)
}

// SetChainto When this channel completes, it will trigger the channel indicated by CHAIN_TO. Disable by setting CHAIN_TO = _(this channel)_.
func (r *RegisterCh4ctrltrigType) SetChainto(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xff87ff)|(uint32(value)<<RegisterCh4ctrltrigFieldChaintoShift))
}

type RegisterCh4ctrltrigFieldTreq_selEnumType uint8

const (
	// RegisterCh4ctrltrigFieldTreqselEnumPio0_tx0 Select PIO0's TX FIFO 0 as TREQ
	RegisterCh4ctrltrigFieldTreqselEnumPio0_tx0 RegisterCh4ctrltrigFieldTreq_selEnumType = 0x0

	// RegisterCh4ctrltrigFieldTreqselEnumPio0_tx1 Select PIO0's TX FIFO 1 as TREQ
	RegisterCh4ctrltrigFieldTreqselEnumPio0_tx1 RegisterCh4ctrltrigFieldTreq_selEnumType = 0x1

	// RegisterCh4ctrltrigFieldTreqselEnumPio0_tx2 Select PIO0's TX FIFO 2 as TREQ
	RegisterCh4ctrltrigFieldTreqselEnumPio0_tx2 RegisterCh4ctrltrigFieldTreq_selEnumType = 0x2

	// RegisterCh4ctrltrigFieldTreqselEnumPio0_tx3 Select PIO0's TX FIFO 3 as TREQ
	RegisterCh4ctrltrigFieldTreqselEnumPio0_tx3 RegisterCh4ctrltrigFieldTreq_selEnumType = 0x3

	// RegisterCh4ctrltrigFieldTreqselEnumPio0_rx0 Select PIO0's RX FIFO 0 as TREQ
	RegisterCh4ctrltrigFieldTreqselEnumPio0_rx0 RegisterCh4ctrltrigFieldTreq_selEnumType = 0x4

	// RegisterCh4ctrltrigFieldTreqselEnumPio0_rx1 Select PIO0's RX FIFO 1 as TREQ
	RegisterCh4ctrltrigFieldTreqselEnumPio0_rx1 RegisterCh4ctrltrigFieldTreq_selEnumType = 0x5

	// RegisterCh4ctrltrigFieldTreqselEnumPio0_rx2 Select PIO0's RX FIFO 2 as TREQ
	RegisterCh4ctrltrigFieldTreqselEnumPio0_rx2 RegisterCh4ctrltrigFieldTreq_selEnumType = 0x6

	// RegisterCh4ctrltrigFieldTreqselEnumPio0_rx3 Select PIO0's RX FIFO 3 as TREQ
	RegisterCh4ctrltrigFieldTreqselEnumPio0_rx3 RegisterCh4ctrltrigFieldTreq_selEnumType = 0x7

	// RegisterCh4ctrltrigFieldTreqselEnumPio1_tx0 Select PIO1's TX FIFO 0 as TREQ
	RegisterCh4ctrltrigFieldTreqselEnumPio1_tx0 RegisterCh4ctrltrigFieldTreq_selEnumType = 0x8

	// RegisterCh4ctrltrigFieldTreqselEnumPio1_tx1 Select PIO1's TX FIFO 1 as TREQ
	RegisterCh4ctrltrigFieldTreqselEnumPio1_tx1 RegisterCh4ctrltrigFieldTreq_selEnumType = 0x9

	// RegisterCh4ctrltrigFieldTreqselEnumPio1_tx2 Select PIO1's TX FIFO 2 as TREQ
	RegisterCh4ctrltrigFieldTreqselEnumPio1_tx2 RegisterCh4ctrltrigFieldTreq_selEnumType = 0xa

	// RegisterCh4ctrltrigFieldTreqselEnumPio1_tx3 Select PIO1's TX FIFO 3 as TREQ
	RegisterCh4ctrltrigFieldTreqselEnumPio1_tx3 RegisterCh4ctrltrigFieldTreq_selEnumType = 0xb

	// RegisterCh4ctrltrigFieldTreqselEnumPio1_rx0 Select PIO1's RX FIFO 0 as TREQ
	RegisterCh4ctrltrigFieldTreqselEnumPio1_rx0 RegisterCh4ctrltrigFieldTreq_selEnumType = 0xc

	// RegisterCh4ctrltrigFieldTreqselEnumPio1_rx1 Select PIO1's RX FIFO 1 as TREQ
	RegisterCh4ctrltrigFieldTreqselEnumPio1_rx1 RegisterCh4ctrltrigFieldTreq_selEnumType = 0xd

	// RegisterCh4ctrltrigFieldTreqselEnumPio1_rx2 Select PIO1's RX FIFO 2 as TREQ
	RegisterCh4ctrltrigFieldTreqselEnumPio1_rx2 RegisterCh4ctrltrigFieldTreq_selEnumType = 0xe

	// RegisterCh4ctrltrigFieldTreqselEnumPio1_rx3 Select PIO1's RX FIFO 3 as TREQ
	RegisterCh4ctrltrigFieldTreqselEnumPio1_rx3 RegisterCh4ctrltrigFieldTreq_selEnumType = 0xf

	// RegisterCh4ctrltrigFieldTreqselEnumSpi0_tx Select SPI0's TX FIFO as TREQ
	RegisterCh4ctrltrigFieldTreqselEnumSpi0_tx RegisterCh4ctrltrigFieldTreq_selEnumType = 0x10

	// RegisterCh4ctrltrigFieldTreqselEnumSpi0_rx Select SPI0's RX FIFO as TREQ
	RegisterCh4ctrltrigFieldTreqselEnumSpi0_rx RegisterCh4ctrltrigFieldTreq_selEnumType = 0x11

	// RegisterCh4ctrltrigFieldTreqselEnumSpi1_tx Select SPI1's TX FIFO as TREQ
	RegisterCh4ctrltrigFieldTreqselEnumSpi1_tx RegisterCh4ctrltrigFieldTreq_selEnumType = 0x12

	// RegisterCh4ctrltrigFieldTreqselEnumSpi1_rx Select SPI1's RX FIFO as TREQ
	RegisterCh4ctrltrigFieldTreqselEnumSpi1_rx RegisterCh4ctrltrigFieldTreq_selEnumType = 0x13

	// RegisterCh4ctrltrigFieldTreqselEnumUart0_tx Select UART0's TX FIFO as TREQ
	RegisterCh4ctrltrigFieldTreqselEnumUart0_tx RegisterCh4ctrltrigFieldTreq_selEnumType = 0x14

	// RegisterCh4ctrltrigFieldTreqselEnumUart0_rx Select UART0's RX FIFO as TREQ
	RegisterCh4ctrltrigFieldTreqselEnumUart0_rx RegisterCh4ctrltrigFieldTreq_selEnumType = 0x15

	// RegisterCh4ctrltrigFieldTreqselEnumUart1_tx Select UART1's TX FIFO as TREQ
	RegisterCh4ctrltrigFieldTreqselEnumUart1_tx RegisterCh4ctrltrigFieldTreq_selEnumType = 0x16

	// RegisterCh4ctrltrigFieldTreqselEnumUart1_rx Select UART1's RX FIFO as TREQ
	RegisterCh4ctrltrigFieldTreqselEnumUart1_rx RegisterCh4ctrltrigFieldTreq_selEnumType = 0x17

	// RegisterCh4ctrltrigFieldTreqselEnumPwm_wrap0 Select PWM Counter 0's Wrap Value as TREQ
	RegisterCh4ctrltrigFieldTreqselEnumPwm_wrap0 RegisterCh4ctrltrigFieldTreq_selEnumType = 0x18

	// RegisterCh4ctrltrigFieldTreqselEnumPwm_wrap1 Select PWM Counter 1's Wrap Value as TREQ
	RegisterCh4ctrltrigFieldTreqselEnumPwm_wrap1 RegisterCh4ctrltrigFieldTreq_selEnumType = 0x19

	// RegisterCh4ctrltrigFieldTreqselEnumPwm_wrap2 Select PWM Counter 2's Wrap Value as TREQ
	RegisterCh4ctrltrigFieldTreqselEnumPwm_wrap2 RegisterCh4ctrltrigFieldTreq_selEnumType = 0x1a

	// RegisterCh4ctrltrigFieldTreqselEnumPwm_wrap3 Select PWM Counter 3's Wrap Value as TREQ
	RegisterCh4ctrltrigFieldTreqselEnumPwm_wrap3 RegisterCh4ctrltrigFieldTreq_selEnumType = 0x1b

	// RegisterCh4ctrltrigFieldTreqselEnumPwm_wrap4 Select PWM Counter 4's Wrap Value as TREQ
	RegisterCh4ctrltrigFieldTreqselEnumPwm_wrap4 RegisterCh4ctrltrigFieldTreq_selEnumType = 0x1c

	// RegisterCh4ctrltrigFieldTreqselEnumPwm_wrap5 Select PWM Counter 5's Wrap Value as TREQ
	RegisterCh4ctrltrigFieldTreqselEnumPwm_wrap5 RegisterCh4ctrltrigFieldTreq_selEnumType = 0x1d

	// RegisterCh4ctrltrigFieldTreqselEnumPwm_wrap6 Select PWM Counter 6's Wrap Value as TREQ
	RegisterCh4ctrltrigFieldTreqselEnumPwm_wrap6 RegisterCh4ctrltrigFieldTreq_selEnumType = 0x1e

	// RegisterCh4ctrltrigFieldTreqselEnumPwm_wrap7 Select PWM Counter 7's Wrap Value as TREQ
	RegisterCh4ctrltrigFieldTreqselEnumPwm_wrap7 RegisterCh4ctrltrigFieldTreq_selEnumType = 0x1f

	// RegisterCh4ctrltrigFieldTreqselEnumI2c0_tx Select I2C0's TX FIFO as TREQ
	RegisterCh4ctrltrigFieldTreqselEnumI2c0_tx RegisterCh4ctrltrigFieldTreq_selEnumType = 0x20

	// RegisterCh4ctrltrigFieldTreqselEnumI2c0_rx Select I2C0's RX FIFO as TREQ
	RegisterCh4ctrltrigFieldTreqselEnumI2c0_rx RegisterCh4ctrltrigFieldTreq_selEnumType = 0x21

	// RegisterCh4ctrltrigFieldTreqselEnumI2c1_tx Select I2C1's TX FIFO as TREQ
	RegisterCh4ctrltrigFieldTreqselEnumI2c1_tx RegisterCh4ctrltrigFieldTreq_selEnumType = 0x22

	// RegisterCh4ctrltrigFieldTreqselEnumI2c1_rx Select I2C1's RX FIFO as TREQ
	RegisterCh4ctrltrigFieldTreqselEnumI2c1_rx RegisterCh4ctrltrigFieldTreq_selEnumType = 0x23

	// RegisterCh4ctrltrigFieldTreqselEnumAdc Select the ADC as TREQ
	RegisterCh4ctrltrigFieldTreqselEnumAdc RegisterCh4ctrltrigFieldTreq_selEnumType = 0x24

	// RegisterCh4ctrltrigFieldTreqselEnumXip_stream Select the XIP Streaming FIFO as TREQ
	RegisterCh4ctrltrigFieldTreqselEnumXip_stream RegisterCh4ctrltrigFieldTreq_selEnumType = 0x25

	// RegisterCh4ctrltrigFieldTreqselEnumXip_ssitx Select the XIP SSI TX FIFO as TREQ
	RegisterCh4ctrltrigFieldTreqselEnumXip_ssitx RegisterCh4ctrltrigFieldTreq_selEnumType = 0x26

	// RegisterCh4ctrltrigFieldTreqselEnumXip_ssirx Select the XIP SSI RX FIFO as TREQ
	RegisterCh4ctrltrigFieldTreqselEnumXip_ssirx RegisterCh4ctrltrigFieldTreq_selEnumType = 0x27

	// RegisterCh4ctrltrigFieldTreqselEnumTimer0 Select Timer 0 as TREQ
	RegisterCh4ctrltrigFieldTreqselEnumTimer0 RegisterCh4ctrltrigFieldTreq_selEnumType = 0x3b

	// RegisterCh4ctrltrigFieldTreqselEnumTimer1 Select Timer 1 as TREQ
	RegisterCh4ctrltrigFieldTreqselEnumTimer1 RegisterCh4ctrltrigFieldTreq_selEnumType = 0x3c

	// RegisterCh4ctrltrigFieldTreqselEnumTimer2 Select Timer 2 as TREQ (Optional)
	RegisterCh4ctrltrigFieldTreqselEnumTimer2 RegisterCh4ctrltrigFieldTreq_selEnumType = 0x3d

	// RegisterCh4ctrltrigFieldTreqselEnumTimer3 Select Timer 3 as TREQ (Optional)
	RegisterCh4ctrltrigFieldTreqselEnumTimer3 RegisterCh4ctrltrigFieldTreq_selEnumType = 0x3e

	// RegisterCh4ctrltrigFieldTreqselEnumPermanent Permanent request, for unpaced transfers.
	RegisterCh4ctrltrigFieldTreqselEnumPermanent RegisterCh4ctrltrigFieldTreq_selEnumType = 0x3f

	RegisterCh4ctrltrigFieldTreqselShift = 15
	RegisterCh4ctrltrigFieldTreqselMask  = 0x1f8000
)

// GetTreqsel Select a Transfer Request signal. The channel uses the transfer request signal to pace its data transfer rate. Sources for TREQ signals are internal (TIMERS) or external (DREQ, a Data Request from the system). 0x0 to 0x3a -> select DREQ n as TREQ
func (r *RegisterCh4ctrltrigType) GetTreqsel() RegisterCh4ctrltrigFieldTreq_selEnumType {
	return RegisterCh4ctrltrigFieldTreq_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh4ctrltrigFieldTreqselMask) >> RegisterCh4ctrltrigFieldTreqselShift)
}

// SetTreqsel Select a Transfer Request signal. The channel uses the transfer request signal to pace its data transfer rate. Sources for TREQ signals are internal (TIMERS) or external (DREQ, a Data Request from the system). 0x0 to 0x3a -> select DREQ n as TREQ
func (r *RegisterCh4ctrltrigType) SetTreqsel(value RegisterCh4ctrltrigFieldTreq_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xe07fff)|(uint32(value)<<RegisterCh4ctrltrigFieldTreqselShift))
}

const (
	RegisterCh4ctrltrigFieldIrqquietShift = 21
	RegisterCh4ctrltrigFieldIrqquietMask  = 0x200000
)

// GetIrqquiet In QUIET mode, the channel does not generate IRQs at the end of every transfer block. Instead, an IRQ is raised when NULL is written to a trigger register, indicating the end of a control block chain. This reduces the number of interrupts to be serviced by the CPU when transferring a DMA chain of many small control blocks.
func (r *RegisterCh4ctrltrigType) GetIrqquiet() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh4ctrltrigFieldIrqquietMask) != 0
}

// SetIrqquiet In QUIET mode, the channel does not generate IRQs at the end of every transfer block. Instead, an IRQ is raised when NULL is written to a trigger register, indicating the end of a control block chain. This reduces the number of interrupts to be serviced by the CPU when transferring a DMA chain of many small control blocks.
func (r *RegisterCh4ctrltrigType) SetIrqquiet(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdfffff)|RegisterCh4ctrltrigFieldIrqquietMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdfffff)&^RegisterCh4ctrltrigFieldIrqquietMask)
	}
}

const (
	RegisterCh4ctrltrigFieldBswapShift = 22
	RegisterCh4ctrltrigFieldBswapMask  = 0x400000
)

// GetBswap Apply byte-swap transformation to DMA data. For byte data, this has no effect. For halfword data, the two bytes of each halfword are swapped. For word data, the four bytes of each word are swapped to reverse order.
func (r *RegisterCh4ctrltrigType) GetBswap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh4ctrltrigFieldBswapMask) != 0
}

// SetBswap Apply byte-swap transformation to DMA data. For byte data, this has no effect. For halfword data, the two bytes of each halfword are swapped. For word data, the four bytes of each word are swapped to reverse order.
func (r *RegisterCh4ctrltrigType) SetBswap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbfffff)|RegisterCh4ctrltrigFieldBswapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbfffff)&^RegisterCh4ctrltrigFieldBswapMask)
	}
}

const (
	RegisterCh4ctrltrigFieldSniffenShift = 23
	RegisterCh4ctrltrigFieldSniffenMask  = 0x800000
)

// GetSniffen If 1, this channel's data transfers are visible to the sniff hardware, and each transfer will advance the state of the checksum. This only applies if the sniff hardware is enabled, and has this channel selected. This allows checksum to be enabled or disabled on a per-control- block basis.
func (r *RegisterCh4ctrltrigType) GetSniffen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh4ctrltrigFieldSniffenMask) != 0
}

// SetSniffen If 1, this channel's data transfers are visible to the sniff hardware, and each transfer will advance the state of the checksum. This only applies if the sniff hardware is enabled, and has this channel selected. This allows checksum to be enabled or disabled on a per-control- block basis.
func (r *RegisterCh4ctrltrigType) SetSniffen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fffff)|RegisterCh4ctrltrigFieldSniffenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fffff)&^RegisterCh4ctrltrigFieldSniffenMask)
	}
}

const (
	RegisterCh4ctrltrigFieldBusyShift = 24
	RegisterCh4ctrltrigFieldBusyMask  = 0x1000000
)

// GetBusy This flag goes high when the channel starts a new transfer sequence, and low when the last transfer of that sequence completes. Clearing EN while BUSY is high pauses the channel, and BUSY will stay high while paused. To terminate a sequence early (and clear the BUSY flag), see CHAN_ABORT.
func (r *RegisterCh4ctrltrigType) GetBusy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh4ctrltrigFieldBusyMask) != 0
}

const (
	RegisterCh4ctrltrigFieldWriteerrorShift = 29
	RegisterCh4ctrltrigFieldWriteerrorMask  = 0x20000000
)

// GetWriteerror If 1, the channel received a write bus error. Write one to clear. WRITE_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 5 transfers later)
func (r *RegisterCh4ctrltrigType) GetWriteerror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh4ctrltrigFieldWriteerrorMask) != 0
}

// ClearWriteerror If 1, the channel received a write bus error. Write one to clear. WRITE_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 5 transfers later)
//
// ClearWriteerror clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCh4ctrltrigType) ClearWriteerror() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)|RegisterCh4ctrltrigFieldWriteerrorMask)
}

const (
	RegisterCh4ctrltrigFieldReaderrorShift = 30
	RegisterCh4ctrltrigFieldReaderrorMask  = 0x40000000
)

// GetReaderror If 1, the channel received a read bus error. Write one to clear. READ_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 3 transfers later)
func (r *RegisterCh4ctrltrigType) GetReaderror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh4ctrltrigFieldReaderrorMask) != 0
}

// ClearReaderror If 1, the channel received a read bus error. Write one to clear. READ_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 3 transfers later)
//
// ClearReaderror clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCh4ctrltrigType) ClearReaderror() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)|RegisterCh4ctrltrigFieldReaderrorMask)
}

const (
	RegisterCh4ctrltrigFieldAhberrorShift = 31
	RegisterCh4ctrltrigFieldAhberrorMask  = 0x80000000
)

// GetAhberror Logical OR of the READ_ERROR and WRITE_ERROR flags. The channel halts when it encounters any bus error, and always raises its channel IRQ flag.
func (r *RegisterCh4ctrltrigType) GetAhberror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh4ctrltrigFieldAhberrorMask) != 0
}

// RegisterCh4al1ctrlType Alias for channel 4 CTRL register
type RegisterCh4al1ctrlType uint32

func (r *RegisterCh4al1ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh4al1ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh4al1ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh4al1ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh4al1ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh4al1ctrlFieldCh4al1ctrlShift = 0
	RegisterCh4al1ctrlFieldCh4al1ctrlMask  = 0xffffffff
)

func (r *RegisterCh4al1ctrlType) GetCh4al1ctrl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh4al1ctrlFieldCh4al1ctrlMask) >> RegisterCh4al1ctrlFieldCh4al1ctrlShift)
}

func (r *RegisterCh4al1ctrlType) SetCh4al1ctrl(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh4al1ctrlFieldCh4al1ctrlMask)|(uint32(value)<<RegisterCh4al1ctrlFieldCh4al1ctrlShift))
}

// RegisterCh4al1readaddrType Alias for channel 4 READ_ADDR register
type RegisterCh4al1readaddrType uint32

func (r *RegisterCh4al1readaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh4al1readaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh4al1readaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh4al1readaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh4al1readaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh4al1readaddrFieldCh4al1readaddrShift = 0
	RegisterCh4al1readaddrFieldCh4al1readaddrMask  = 0xffffffff
)

func (r *RegisterCh4al1readaddrType) GetCh4al1readaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh4al1readaddrFieldCh4al1readaddrMask) >> RegisterCh4al1readaddrFieldCh4al1readaddrShift)
}

func (r *RegisterCh4al1readaddrType) SetCh4al1readaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh4al1readaddrFieldCh4al1readaddrMask)|(uint32(value)<<RegisterCh4al1readaddrFieldCh4al1readaddrShift))
}

// RegisterCh4al1writeaddrType Alias for channel 4 WRITE_ADDR register
type RegisterCh4al1writeaddrType uint32

func (r *RegisterCh4al1writeaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh4al1writeaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh4al1writeaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh4al1writeaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh4al1writeaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh4al1writeaddrFieldCh4al1writeaddrShift = 0
	RegisterCh4al1writeaddrFieldCh4al1writeaddrMask  = 0xffffffff
)

func (r *RegisterCh4al1writeaddrType) GetCh4al1writeaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh4al1writeaddrFieldCh4al1writeaddrMask) >> RegisterCh4al1writeaddrFieldCh4al1writeaddrShift)
}

func (r *RegisterCh4al1writeaddrType) SetCh4al1writeaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh4al1writeaddrFieldCh4al1writeaddrMask)|(uint32(value)<<RegisterCh4al1writeaddrFieldCh4al1writeaddrShift))
}

// RegisterCh4al1transcounttrigType Alias for channel 4 TRANS_COUNT register This is a trigger register (0xc). Writing a nonzero value will reload the channel counter and start the channel.
type RegisterCh4al1transcounttrigType uint32

func (r *RegisterCh4al1transcounttrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh4al1transcounttrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh4al1transcounttrigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh4al1transcounttrigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh4al1transcounttrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh4al1transcounttrigFieldCh4al1transcounttrigShift = 0
	RegisterCh4al1transcounttrigFieldCh4al1transcounttrigMask  = 0xffffffff
)

func (r *RegisterCh4al1transcounttrigType) GetCh4al1transcounttrig() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh4al1transcounttrigFieldCh4al1transcounttrigMask) >> RegisterCh4al1transcounttrigFieldCh4al1transcounttrigShift)
}

func (r *RegisterCh4al1transcounttrigType) SetCh4al1transcounttrig(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh4al1transcounttrigFieldCh4al1transcounttrigMask)|(uint32(value)<<RegisterCh4al1transcounttrigFieldCh4al1transcounttrigShift))
}

// RegisterCh4al2ctrlType Alias for channel 4 CTRL register
type RegisterCh4al2ctrlType uint32

func (r *RegisterCh4al2ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh4al2ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh4al2ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh4al2ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh4al2ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh4al2ctrlFieldCh4al2ctrlShift = 0
	RegisterCh4al2ctrlFieldCh4al2ctrlMask  = 0xffffffff
)

func (r *RegisterCh4al2ctrlType) GetCh4al2ctrl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh4al2ctrlFieldCh4al2ctrlMask) >> RegisterCh4al2ctrlFieldCh4al2ctrlShift)
}

func (r *RegisterCh4al2ctrlType) SetCh4al2ctrl(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh4al2ctrlFieldCh4al2ctrlMask)|(uint32(value)<<RegisterCh4al2ctrlFieldCh4al2ctrlShift))
}

// RegisterCh4al2transcountType Alias for channel 4 TRANS_COUNT register
type RegisterCh4al2transcountType uint32

func (r *RegisterCh4al2transcountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh4al2transcountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh4al2transcountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh4al2transcountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh4al2transcountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh4al2transcountFieldCh4al2transcountShift = 0
	RegisterCh4al2transcountFieldCh4al2transcountMask  = 0xffffffff
)

func (r *RegisterCh4al2transcountType) GetCh4al2transcount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh4al2transcountFieldCh4al2transcountMask) >> RegisterCh4al2transcountFieldCh4al2transcountShift)
}

func (r *RegisterCh4al2transcountType) SetCh4al2transcount(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh4al2transcountFieldCh4al2transcountMask)|(uint32(value)<<RegisterCh4al2transcountFieldCh4al2transcountShift))
}

// RegisterCh4al2readaddrType Alias for channel 4 READ_ADDR register
type RegisterCh4al2readaddrType uint32

func (r *RegisterCh4al2readaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh4al2readaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh4al2readaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh4al2readaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh4al2readaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh4al2readaddrFieldCh4al2readaddrShift = 0
	RegisterCh4al2readaddrFieldCh4al2readaddrMask  = 0xffffffff
)

func (r *RegisterCh4al2readaddrType) GetCh4al2readaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh4al2readaddrFieldCh4al2readaddrMask) >> RegisterCh4al2readaddrFieldCh4al2readaddrShift)
}

func (r *RegisterCh4al2readaddrType) SetCh4al2readaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh4al2readaddrFieldCh4al2readaddrMask)|(uint32(value)<<RegisterCh4al2readaddrFieldCh4al2readaddrShift))
}

// RegisterCh4al2writeaddrtrigType Alias for channel 4 WRITE_ADDR register This is a trigger register (0xc). Writing a nonzero value will reload the channel counter and start the channel.
type RegisterCh4al2writeaddrtrigType uint32

func (r *RegisterCh4al2writeaddrtrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh4al2writeaddrtrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh4al2writeaddrtrigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh4al2writeaddrtrigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh4al2writeaddrtrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh4al2writeaddrtrigFieldCh4al2writeaddrtrigShift = 0
	RegisterCh4al2writeaddrtrigFieldCh4al2writeaddrtrigMask  = 0xffffffff
)

func (r *RegisterCh4al2writeaddrtrigType) GetCh4al2writeaddrtrig() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh4al2writeaddrtrigFieldCh4al2writeaddrtrigMask) >> RegisterCh4al2writeaddrtrigFieldCh4al2writeaddrtrigShift)
}

func (r *RegisterCh4al2writeaddrtrigType) SetCh4al2writeaddrtrig(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh4al2writeaddrtrigFieldCh4al2writeaddrtrigMask)|(uint32(value)<<RegisterCh4al2writeaddrtrigFieldCh4al2writeaddrtrigShift))
}

// RegisterCh4al3ctrlType Alias for channel 4 CTRL register
type RegisterCh4al3ctrlType uint32

func (r *RegisterCh4al3ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh4al3ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh4al3ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh4al3ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh4al3ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh4al3ctrlFieldCh4al3ctrlShift = 0
	RegisterCh4al3ctrlFieldCh4al3ctrlMask  = 0xffffffff
)

func (r *RegisterCh4al3ctrlType) GetCh4al3ctrl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh4al3ctrlFieldCh4al3ctrlMask) >> RegisterCh4al3ctrlFieldCh4al3ctrlShift)
}

func (r *RegisterCh4al3ctrlType) SetCh4al3ctrl(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh4al3ctrlFieldCh4al3ctrlMask)|(uint32(value)<<RegisterCh4al3ctrlFieldCh4al3ctrlShift))
}

// RegisterCh4al3writeaddrType Alias for channel 4 WRITE_ADDR register
type RegisterCh4al3writeaddrType uint32

func (r *RegisterCh4al3writeaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh4al3writeaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh4al3writeaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh4al3writeaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh4al3writeaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh4al3writeaddrFieldCh4al3writeaddrShift = 0
	RegisterCh4al3writeaddrFieldCh4al3writeaddrMask  = 0xffffffff
)

func (r *RegisterCh4al3writeaddrType) GetCh4al3writeaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh4al3writeaddrFieldCh4al3writeaddrMask) >> RegisterCh4al3writeaddrFieldCh4al3writeaddrShift)
}

func (r *RegisterCh4al3writeaddrType) SetCh4al3writeaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh4al3writeaddrFieldCh4al3writeaddrMask)|(uint32(value)<<RegisterCh4al3writeaddrFieldCh4al3writeaddrShift))
}

// RegisterCh4al3transcountType Alias for channel 4 TRANS_COUNT register
type RegisterCh4al3transcountType uint32

func (r *RegisterCh4al3transcountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh4al3transcountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh4al3transcountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh4al3transcountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh4al3transcountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh4al3transcountFieldCh4al3transcountShift = 0
	RegisterCh4al3transcountFieldCh4al3transcountMask  = 0xffffffff
)

func (r *RegisterCh4al3transcountType) GetCh4al3transcount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh4al3transcountFieldCh4al3transcountMask) >> RegisterCh4al3transcountFieldCh4al3transcountShift)
}

func (r *RegisterCh4al3transcountType) SetCh4al3transcount(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh4al3transcountFieldCh4al3transcountMask)|(uint32(value)<<RegisterCh4al3transcountFieldCh4al3transcountShift))
}

// RegisterCh4al3readaddrtrigType Alias for channel 4 READ_ADDR register This is a trigger register (0xc). Writing a nonzero value will reload the channel counter and start the channel.
type RegisterCh4al3readaddrtrigType uint32

func (r *RegisterCh4al3readaddrtrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh4al3readaddrtrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh4al3readaddrtrigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh4al3readaddrtrigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh4al3readaddrtrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh4al3readaddrtrigFieldCh4al3readaddrtrigShift = 0
	RegisterCh4al3readaddrtrigFieldCh4al3readaddrtrigMask  = 0xffffffff
)

func (r *RegisterCh4al3readaddrtrigType) GetCh4al3readaddrtrig() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh4al3readaddrtrigFieldCh4al3readaddrtrigMask) >> RegisterCh4al3readaddrtrigFieldCh4al3readaddrtrigShift)
}

func (r *RegisterCh4al3readaddrtrigType) SetCh4al3readaddrtrig(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh4al3readaddrtrigFieldCh4al3readaddrtrigMask)|(uint32(value)<<RegisterCh4al3readaddrtrigFieldCh4al3readaddrtrigShift))
}

// RegisterCh5readaddrType DMA Channel 5 Read Address pointer
type RegisterCh5readaddrType uint32

func (r *RegisterCh5readaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh5readaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh5readaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh5readaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh5readaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh5readaddrFieldCh5readaddrShift = 0
	RegisterCh5readaddrFieldCh5readaddrMask  = 0xffffffff
)

// GetCh5readaddr This register updates automatically each time a read completes. The current value is the next address to be read by this channel.
func (r *RegisterCh5readaddrType) GetCh5readaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh5readaddrFieldCh5readaddrMask) >> RegisterCh5readaddrFieldCh5readaddrShift)
}

// SetCh5readaddr This register updates automatically each time a read completes. The current value is the next address to be read by this channel.
func (r *RegisterCh5readaddrType) SetCh5readaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh5readaddrFieldCh5readaddrMask)|(uint32(value)<<RegisterCh5readaddrFieldCh5readaddrShift))
}

// RegisterCh5writeaddrType DMA Channel 5 Write Address pointer
type RegisterCh5writeaddrType uint32

func (r *RegisterCh5writeaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh5writeaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh5writeaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh5writeaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh5writeaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh5writeaddrFieldCh5writeaddrShift = 0
	RegisterCh5writeaddrFieldCh5writeaddrMask  = 0xffffffff
)

// GetCh5writeaddr This register updates automatically each time a write completes. The current value is the next address to be written by this channel.
func (r *RegisterCh5writeaddrType) GetCh5writeaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh5writeaddrFieldCh5writeaddrMask) >> RegisterCh5writeaddrFieldCh5writeaddrShift)
}

// SetCh5writeaddr This register updates automatically each time a write completes. The current value is the next address to be written by this channel.
func (r *RegisterCh5writeaddrType) SetCh5writeaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh5writeaddrFieldCh5writeaddrMask)|(uint32(value)<<RegisterCh5writeaddrFieldCh5writeaddrShift))
}

// RegisterCh5transcountType DMA Channel 5 Transfer Count
type RegisterCh5transcountType uint32

func (r *RegisterCh5transcountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh5transcountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh5transcountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh5transcountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh5transcountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh5transcountFieldCh5transcountShift = 0
	RegisterCh5transcountFieldCh5transcountMask  = 0xffffffff
)

// GetCh5transcount Program the number of bus transfers a channel will perform before halting. Note that, if transfers are larger than one byte in size, this is not equal to the number of bytes transferred (see CTRL_DATA_SIZE). When the channel is active, reading this register shows the number of transfers remaining, updating automatically each time a write transfer completes. Writing this register sets the RELOAD value for the transfer counter. Each time this channel is triggered, the RELOAD value is copied into the live transfer counter. The channel can be started multiple times, and will perform the same number of transfers each time, as programmed by most recent write. The RELOAD value can be observed at CHx_DBG_TCR. If TRANS_COUNT is used as a trigger, the written value is used immediately as the length of the new transfer sequence, as well as being written to RELOAD.
func (r *RegisterCh5transcountType) GetCh5transcount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh5transcountFieldCh5transcountMask) >> RegisterCh5transcountFieldCh5transcountShift)
}

// SetCh5transcount Program the number of bus transfers a channel will perform before halting. Note that, if transfers are larger than one byte in size, this is not equal to the number of bytes transferred (see CTRL_DATA_SIZE). When the channel is active, reading this register shows the number of transfers remaining, updating automatically each time a write transfer completes. Writing this register sets the RELOAD value for the transfer counter. Each time this channel is triggered, the RELOAD value is copied into the live transfer counter. The channel can be started multiple times, and will perform the same number of transfers each time, as programmed by most recent write. The RELOAD value can be observed at CHx_DBG_TCR. If TRANS_COUNT is used as a trigger, the written value is used immediately as the length of the new transfer sequence, as well as being written to RELOAD.
func (r *RegisterCh5transcountType) SetCh5transcount(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh5transcountFieldCh5transcountMask)|(uint32(value)<<RegisterCh5transcountFieldCh5transcountShift))
}

// RegisterCh5ctrltrigType DMA Channel 5 Control and Status
type RegisterCh5ctrltrigType uint32

func (r *RegisterCh5ctrltrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh5ctrltrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCh5ctrltrigType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCh5ctrltrigType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)&^mask)
}

func (r *RegisterCh5ctrltrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh5ctrltrigFieldEnShift = 0
	RegisterCh5ctrltrigFieldEnMask  = 0x1
)

// GetEn DMA Channel Enable. When 1, the channel will respond to triggering events, which will cause it to become BUSY and start transferring data. When 0, the channel will ignore triggers, stop issuing transfers, and pause the current transfer sequence (i.e. BUSY will remain high if already high)
func (r *RegisterCh5ctrltrigType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh5ctrltrigFieldEnMask) != 0
}

// SetEn DMA Channel Enable. When 1, the channel will respond to triggering events, which will cause it to become BUSY and start transferring data. When 0, the channel will ignore triggers, stop issuing transfers, and pause the current transfer sequence (i.e. BUSY will remain high if already high)
func (r *RegisterCh5ctrltrigType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffe)|RegisterCh5ctrltrigFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffe)&^RegisterCh5ctrltrigFieldEnMask)
	}
}

const (
	RegisterCh5ctrltrigFieldHighpriorityShift = 1
	RegisterCh5ctrltrigFieldHighpriorityMask  = 0x2
)

// GetHighpriority HIGH_PRIORITY gives a channel preferential treatment in issue scheduling: in each scheduling round, all high priority channels are considered first, and then only a single low priority channel, before returning to the high priority channels. This only affects the order in which the DMA schedules channels. The DMA's bus priority is not changed. If the DMA is not saturated then a low priority channel will see no loss of throughput.
func (r *RegisterCh5ctrltrigType) GetHighpriority() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh5ctrltrigFieldHighpriorityMask) != 0
}

// SetHighpriority HIGH_PRIORITY gives a channel preferential treatment in issue scheduling: in each scheduling round, all high priority channels are considered first, and then only a single low priority channel, before returning to the high priority channels. This only affects the order in which the DMA schedules channels. The DMA's bus priority is not changed. If the DMA is not saturated then a low priority channel will see no loss of throughput.
func (r *RegisterCh5ctrltrigType) SetHighpriority(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffd)|RegisterCh5ctrltrigFieldHighpriorityMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffd)&^RegisterCh5ctrltrigFieldHighpriorityMask)
	}
}

type RegisterCh5ctrltrigFieldData_sizeEnumType uint8

const (
	RegisterCh5ctrltrigFieldDatasizeEnumSize_byte     RegisterCh5ctrltrigFieldData_sizeEnumType = 0x0
	RegisterCh5ctrltrigFieldDatasizeEnumSize_halfword RegisterCh5ctrltrigFieldData_sizeEnumType = 0x1
	RegisterCh5ctrltrigFieldDatasizeEnumSize_word     RegisterCh5ctrltrigFieldData_sizeEnumType = 0x2

	RegisterCh5ctrltrigFieldDatasizeShift = 2
	RegisterCh5ctrltrigFieldDatasizeMask  = 0xc
)

// GetDatasize Set the size of each bus transfer (byte/halfword/word). READ_ADDR and WRITE_ADDR advance by this amount (1/2/4 bytes) with each transfer.
func (r *RegisterCh5ctrltrigType) GetDatasize() RegisterCh5ctrltrigFieldData_sizeEnumType {
	return RegisterCh5ctrltrigFieldData_sizeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh5ctrltrigFieldDatasizeMask) >> RegisterCh5ctrltrigFieldDatasizeShift)
}

// SetDatasize Set the size of each bus transfer (byte/halfword/word). READ_ADDR and WRITE_ADDR advance by this amount (1/2/4 bytes) with each transfer.
func (r *RegisterCh5ctrltrigType) SetDatasize(value RegisterCh5ctrltrigFieldData_sizeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffff3)|(uint32(value)<<RegisterCh5ctrltrigFieldDatasizeShift))
}

const (
	RegisterCh5ctrltrigFieldIncrreadShift = 4
	RegisterCh5ctrltrigFieldIncrreadMask  = 0x10
)

// GetIncrread If 1, the read address increments with each transfer. If 0, each read is directed to the same, initial address. Generally this should be disabled for peripheral-to-memory transfers.
func (r *RegisterCh5ctrltrigType) GetIncrread() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh5ctrltrigFieldIncrreadMask) != 0
}

// SetIncrread If 1, the read address increments with each transfer. If 0, each read is directed to the same, initial address. Generally this should be disabled for peripheral-to-memory transfers.
func (r *RegisterCh5ctrltrigType) SetIncrread(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffef)|RegisterCh5ctrltrigFieldIncrreadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffef)&^RegisterCh5ctrltrigFieldIncrreadMask)
	}
}

const (
	RegisterCh5ctrltrigFieldIncrwriteShift = 5
	RegisterCh5ctrltrigFieldIncrwriteMask  = 0x20
)

// GetIncrwrite If 1, the write address increments with each transfer. If 0, each write is directed to the same, initial address. Generally this should be disabled for memory-to-peripheral transfers.
func (r *RegisterCh5ctrltrigType) GetIncrwrite() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh5ctrltrigFieldIncrwriteMask) != 0
}

// SetIncrwrite If 1, the write address increments with each transfer. If 0, each write is directed to the same, initial address. Generally this should be disabled for memory-to-peripheral transfers.
func (r *RegisterCh5ctrltrigType) SetIncrwrite(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffdf)|RegisterCh5ctrltrigFieldIncrwriteMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffdf)&^RegisterCh5ctrltrigFieldIncrwriteMask)
	}
}

type RegisterCh5ctrltrigFieldRing_sizeEnumType uint8

const (
	RegisterCh5ctrltrigFieldRingsizeEnumRing_none RegisterCh5ctrltrigFieldRing_sizeEnumType = 0x0

	RegisterCh5ctrltrigFieldRingsizeShift = 6
	RegisterCh5ctrltrigFieldRingsizeMask  = 0x3c0
)

// GetRingsize Size of address wrap region. If 0, don't wrap. For values n > 0, only the lower n bits of the address will change. This wraps the address on a (1 << n) byte boundary, facilitating access to naturally-aligned ring buffers. Ring sizes between 2 and 32768 bytes are possible. This can apply to either read or write addresses, based on value of RING_SEL.
func (r *RegisterCh5ctrltrigType) GetRingsize() RegisterCh5ctrltrigFieldRing_sizeEnumType {
	return RegisterCh5ctrltrigFieldRing_sizeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh5ctrltrigFieldRingsizeMask) >> RegisterCh5ctrltrigFieldRingsizeShift)
}

// SetRingsize Size of address wrap region. If 0, don't wrap. For values n > 0, only the lower n bits of the address will change. This wraps the address on a (1 << n) byte boundary, facilitating access to naturally-aligned ring buffers. Ring sizes between 2 and 32768 bytes are possible. This can apply to either read or write addresses, based on value of RING_SEL.
func (r *RegisterCh5ctrltrigType) SetRingsize(value RegisterCh5ctrltrigFieldRing_sizeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffc3f)|(uint32(value)<<RegisterCh5ctrltrigFieldRingsizeShift))
}

const (
	RegisterCh5ctrltrigFieldRingselShift = 10
	RegisterCh5ctrltrigFieldRingselMask  = 0x400
)

// GetRingsel Select whether RING_SIZE applies to read or write addresses. If 0, read addresses are wrapped on a (1 << RING_SIZE) boundary. If 1, write addresses are wrapped.
func (r *RegisterCh5ctrltrigType) GetRingsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh5ctrltrigFieldRingselMask) != 0
}

// SetRingsel Select whether RING_SIZE applies to read or write addresses. If 0, read addresses are wrapped on a (1 << RING_SIZE) boundary. If 1, write addresses are wrapped.
func (r *RegisterCh5ctrltrigType) SetRingsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffbff)|RegisterCh5ctrltrigFieldRingselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffbff)&^RegisterCh5ctrltrigFieldRingselMask)
	}
}

const (
	RegisterCh5ctrltrigFieldChaintoShift = 11
	RegisterCh5ctrltrigFieldChaintoMask  = 0x7800
)

// GetChainto When this channel completes, it will trigger the channel indicated by CHAIN_TO. Disable by setting CHAIN_TO = _(this channel)_.
func (r *RegisterCh5ctrltrigType) GetChainto() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh5ctrltrigFieldChaintoMask) >> RegisterCh5ctrltrigFieldChaintoShift)
}

// SetChainto When this channel completes, it will trigger the channel indicated by CHAIN_TO. Disable by setting CHAIN_TO = _(this channel)_.
func (r *RegisterCh5ctrltrigType) SetChainto(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xff87ff)|(uint32(value)<<RegisterCh5ctrltrigFieldChaintoShift))
}

type RegisterCh5ctrltrigFieldTreq_selEnumType uint8

const (
	// RegisterCh5ctrltrigFieldTreqselEnumPio0_tx0 Select PIO0's TX FIFO 0 as TREQ
	RegisterCh5ctrltrigFieldTreqselEnumPio0_tx0 RegisterCh5ctrltrigFieldTreq_selEnumType = 0x0

	// RegisterCh5ctrltrigFieldTreqselEnumPio0_tx1 Select PIO0's TX FIFO 1 as TREQ
	RegisterCh5ctrltrigFieldTreqselEnumPio0_tx1 RegisterCh5ctrltrigFieldTreq_selEnumType = 0x1

	// RegisterCh5ctrltrigFieldTreqselEnumPio0_tx2 Select PIO0's TX FIFO 2 as TREQ
	RegisterCh5ctrltrigFieldTreqselEnumPio0_tx2 RegisterCh5ctrltrigFieldTreq_selEnumType = 0x2

	// RegisterCh5ctrltrigFieldTreqselEnumPio0_tx3 Select PIO0's TX FIFO 3 as TREQ
	RegisterCh5ctrltrigFieldTreqselEnumPio0_tx3 RegisterCh5ctrltrigFieldTreq_selEnumType = 0x3

	// RegisterCh5ctrltrigFieldTreqselEnumPio0_rx0 Select PIO0's RX FIFO 0 as TREQ
	RegisterCh5ctrltrigFieldTreqselEnumPio0_rx0 RegisterCh5ctrltrigFieldTreq_selEnumType = 0x4

	// RegisterCh5ctrltrigFieldTreqselEnumPio0_rx1 Select PIO0's RX FIFO 1 as TREQ
	RegisterCh5ctrltrigFieldTreqselEnumPio0_rx1 RegisterCh5ctrltrigFieldTreq_selEnumType = 0x5

	// RegisterCh5ctrltrigFieldTreqselEnumPio0_rx2 Select PIO0's RX FIFO 2 as TREQ
	RegisterCh5ctrltrigFieldTreqselEnumPio0_rx2 RegisterCh5ctrltrigFieldTreq_selEnumType = 0x6

	// RegisterCh5ctrltrigFieldTreqselEnumPio0_rx3 Select PIO0's RX FIFO 3 as TREQ
	RegisterCh5ctrltrigFieldTreqselEnumPio0_rx3 RegisterCh5ctrltrigFieldTreq_selEnumType = 0x7

	// RegisterCh5ctrltrigFieldTreqselEnumPio1_tx0 Select PIO1's TX FIFO 0 as TREQ
	RegisterCh5ctrltrigFieldTreqselEnumPio1_tx0 RegisterCh5ctrltrigFieldTreq_selEnumType = 0x8

	// RegisterCh5ctrltrigFieldTreqselEnumPio1_tx1 Select PIO1's TX FIFO 1 as TREQ
	RegisterCh5ctrltrigFieldTreqselEnumPio1_tx1 RegisterCh5ctrltrigFieldTreq_selEnumType = 0x9

	// RegisterCh5ctrltrigFieldTreqselEnumPio1_tx2 Select PIO1's TX FIFO 2 as TREQ
	RegisterCh5ctrltrigFieldTreqselEnumPio1_tx2 RegisterCh5ctrltrigFieldTreq_selEnumType = 0xa

	// RegisterCh5ctrltrigFieldTreqselEnumPio1_tx3 Select PIO1's TX FIFO 3 as TREQ
	RegisterCh5ctrltrigFieldTreqselEnumPio1_tx3 RegisterCh5ctrltrigFieldTreq_selEnumType = 0xb

	// RegisterCh5ctrltrigFieldTreqselEnumPio1_rx0 Select PIO1's RX FIFO 0 as TREQ
	RegisterCh5ctrltrigFieldTreqselEnumPio1_rx0 RegisterCh5ctrltrigFieldTreq_selEnumType = 0xc

	// RegisterCh5ctrltrigFieldTreqselEnumPio1_rx1 Select PIO1's RX FIFO 1 as TREQ
	RegisterCh5ctrltrigFieldTreqselEnumPio1_rx1 RegisterCh5ctrltrigFieldTreq_selEnumType = 0xd

	// RegisterCh5ctrltrigFieldTreqselEnumPio1_rx2 Select PIO1's RX FIFO 2 as TREQ
	RegisterCh5ctrltrigFieldTreqselEnumPio1_rx2 RegisterCh5ctrltrigFieldTreq_selEnumType = 0xe

	// RegisterCh5ctrltrigFieldTreqselEnumPio1_rx3 Select PIO1's RX FIFO 3 as TREQ
	RegisterCh5ctrltrigFieldTreqselEnumPio1_rx3 RegisterCh5ctrltrigFieldTreq_selEnumType = 0xf

	// RegisterCh5ctrltrigFieldTreqselEnumSpi0_tx Select SPI0's TX FIFO as TREQ
	RegisterCh5ctrltrigFieldTreqselEnumSpi0_tx RegisterCh5ctrltrigFieldTreq_selEnumType = 0x10

	// RegisterCh5ctrltrigFieldTreqselEnumSpi0_rx Select SPI0's RX FIFO as TREQ
	RegisterCh5ctrltrigFieldTreqselEnumSpi0_rx RegisterCh5ctrltrigFieldTreq_selEnumType = 0x11

	// RegisterCh5ctrltrigFieldTreqselEnumSpi1_tx Select SPI1's TX FIFO as TREQ
	RegisterCh5ctrltrigFieldTreqselEnumSpi1_tx RegisterCh5ctrltrigFieldTreq_selEnumType = 0x12

	// RegisterCh5ctrltrigFieldTreqselEnumSpi1_rx Select SPI1's RX FIFO as TREQ
	RegisterCh5ctrltrigFieldTreqselEnumSpi1_rx RegisterCh5ctrltrigFieldTreq_selEnumType = 0x13

	// RegisterCh5ctrltrigFieldTreqselEnumUart0_tx Select UART0's TX FIFO as TREQ
	RegisterCh5ctrltrigFieldTreqselEnumUart0_tx RegisterCh5ctrltrigFieldTreq_selEnumType = 0x14

	// RegisterCh5ctrltrigFieldTreqselEnumUart0_rx Select UART0's RX FIFO as TREQ
	RegisterCh5ctrltrigFieldTreqselEnumUart0_rx RegisterCh5ctrltrigFieldTreq_selEnumType = 0x15

	// RegisterCh5ctrltrigFieldTreqselEnumUart1_tx Select UART1's TX FIFO as TREQ
	RegisterCh5ctrltrigFieldTreqselEnumUart1_tx RegisterCh5ctrltrigFieldTreq_selEnumType = 0x16

	// RegisterCh5ctrltrigFieldTreqselEnumUart1_rx Select UART1's RX FIFO as TREQ
	RegisterCh5ctrltrigFieldTreqselEnumUart1_rx RegisterCh5ctrltrigFieldTreq_selEnumType = 0x17

	// RegisterCh5ctrltrigFieldTreqselEnumPwm_wrap0 Select PWM Counter 0's Wrap Value as TREQ
	RegisterCh5ctrltrigFieldTreqselEnumPwm_wrap0 RegisterCh5ctrltrigFieldTreq_selEnumType = 0x18

	// RegisterCh5ctrltrigFieldTreqselEnumPwm_wrap1 Select PWM Counter 1's Wrap Value as TREQ
	RegisterCh5ctrltrigFieldTreqselEnumPwm_wrap1 RegisterCh5ctrltrigFieldTreq_selEnumType = 0x19

	// RegisterCh5ctrltrigFieldTreqselEnumPwm_wrap2 Select PWM Counter 2's Wrap Value as TREQ
	RegisterCh5ctrltrigFieldTreqselEnumPwm_wrap2 RegisterCh5ctrltrigFieldTreq_selEnumType = 0x1a

	// RegisterCh5ctrltrigFieldTreqselEnumPwm_wrap3 Select PWM Counter 3's Wrap Value as TREQ
	RegisterCh5ctrltrigFieldTreqselEnumPwm_wrap3 RegisterCh5ctrltrigFieldTreq_selEnumType = 0x1b

	// RegisterCh5ctrltrigFieldTreqselEnumPwm_wrap4 Select PWM Counter 4's Wrap Value as TREQ
	RegisterCh5ctrltrigFieldTreqselEnumPwm_wrap4 RegisterCh5ctrltrigFieldTreq_selEnumType = 0x1c

	// RegisterCh5ctrltrigFieldTreqselEnumPwm_wrap5 Select PWM Counter 5's Wrap Value as TREQ
	RegisterCh5ctrltrigFieldTreqselEnumPwm_wrap5 RegisterCh5ctrltrigFieldTreq_selEnumType = 0x1d

	// RegisterCh5ctrltrigFieldTreqselEnumPwm_wrap6 Select PWM Counter 6's Wrap Value as TREQ
	RegisterCh5ctrltrigFieldTreqselEnumPwm_wrap6 RegisterCh5ctrltrigFieldTreq_selEnumType = 0x1e

	// RegisterCh5ctrltrigFieldTreqselEnumPwm_wrap7 Select PWM Counter 7's Wrap Value as TREQ
	RegisterCh5ctrltrigFieldTreqselEnumPwm_wrap7 RegisterCh5ctrltrigFieldTreq_selEnumType = 0x1f

	// RegisterCh5ctrltrigFieldTreqselEnumI2c0_tx Select I2C0's TX FIFO as TREQ
	RegisterCh5ctrltrigFieldTreqselEnumI2c0_tx RegisterCh5ctrltrigFieldTreq_selEnumType = 0x20

	// RegisterCh5ctrltrigFieldTreqselEnumI2c0_rx Select I2C0's RX FIFO as TREQ
	RegisterCh5ctrltrigFieldTreqselEnumI2c0_rx RegisterCh5ctrltrigFieldTreq_selEnumType = 0x21

	// RegisterCh5ctrltrigFieldTreqselEnumI2c1_tx Select I2C1's TX FIFO as TREQ
	RegisterCh5ctrltrigFieldTreqselEnumI2c1_tx RegisterCh5ctrltrigFieldTreq_selEnumType = 0x22

	// RegisterCh5ctrltrigFieldTreqselEnumI2c1_rx Select I2C1's RX FIFO as TREQ
	RegisterCh5ctrltrigFieldTreqselEnumI2c1_rx RegisterCh5ctrltrigFieldTreq_selEnumType = 0x23

	// RegisterCh5ctrltrigFieldTreqselEnumAdc Select the ADC as TREQ
	RegisterCh5ctrltrigFieldTreqselEnumAdc RegisterCh5ctrltrigFieldTreq_selEnumType = 0x24

	// RegisterCh5ctrltrigFieldTreqselEnumXip_stream Select the XIP Streaming FIFO as TREQ
	RegisterCh5ctrltrigFieldTreqselEnumXip_stream RegisterCh5ctrltrigFieldTreq_selEnumType = 0x25

	// RegisterCh5ctrltrigFieldTreqselEnumXip_ssitx Select the XIP SSI TX FIFO as TREQ
	RegisterCh5ctrltrigFieldTreqselEnumXip_ssitx RegisterCh5ctrltrigFieldTreq_selEnumType = 0x26

	// RegisterCh5ctrltrigFieldTreqselEnumXip_ssirx Select the XIP SSI RX FIFO as TREQ
	RegisterCh5ctrltrigFieldTreqselEnumXip_ssirx RegisterCh5ctrltrigFieldTreq_selEnumType = 0x27

	// RegisterCh5ctrltrigFieldTreqselEnumTimer0 Select Timer 0 as TREQ
	RegisterCh5ctrltrigFieldTreqselEnumTimer0 RegisterCh5ctrltrigFieldTreq_selEnumType = 0x3b

	// RegisterCh5ctrltrigFieldTreqselEnumTimer1 Select Timer 1 as TREQ
	RegisterCh5ctrltrigFieldTreqselEnumTimer1 RegisterCh5ctrltrigFieldTreq_selEnumType = 0x3c

	// RegisterCh5ctrltrigFieldTreqselEnumTimer2 Select Timer 2 as TREQ (Optional)
	RegisterCh5ctrltrigFieldTreqselEnumTimer2 RegisterCh5ctrltrigFieldTreq_selEnumType = 0x3d

	// RegisterCh5ctrltrigFieldTreqselEnumTimer3 Select Timer 3 as TREQ (Optional)
	RegisterCh5ctrltrigFieldTreqselEnumTimer3 RegisterCh5ctrltrigFieldTreq_selEnumType = 0x3e

	// RegisterCh5ctrltrigFieldTreqselEnumPermanent Permanent request, for unpaced transfers.
	RegisterCh5ctrltrigFieldTreqselEnumPermanent RegisterCh5ctrltrigFieldTreq_selEnumType = 0x3f

	RegisterCh5ctrltrigFieldTreqselShift = 15
	RegisterCh5ctrltrigFieldTreqselMask  = 0x1f8000
)

// GetTreqsel Select a Transfer Request signal. The channel uses the transfer request signal to pace its data transfer rate. Sources for TREQ signals are internal (TIMERS) or external (DREQ, a Data Request from the system). 0x0 to 0x3a -> select DREQ n as TREQ
func (r *RegisterCh5ctrltrigType) GetTreqsel() RegisterCh5ctrltrigFieldTreq_selEnumType {
	return RegisterCh5ctrltrigFieldTreq_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh5ctrltrigFieldTreqselMask) >> RegisterCh5ctrltrigFieldTreqselShift)
}

// SetTreqsel Select a Transfer Request signal. The channel uses the transfer request signal to pace its data transfer rate. Sources for TREQ signals are internal (TIMERS) or external (DREQ, a Data Request from the system). 0x0 to 0x3a -> select DREQ n as TREQ
func (r *RegisterCh5ctrltrigType) SetTreqsel(value RegisterCh5ctrltrigFieldTreq_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xe07fff)|(uint32(value)<<RegisterCh5ctrltrigFieldTreqselShift))
}

const (
	RegisterCh5ctrltrigFieldIrqquietShift = 21
	RegisterCh5ctrltrigFieldIrqquietMask  = 0x200000
)

// GetIrqquiet In QUIET mode, the channel does not generate IRQs at the end of every transfer block. Instead, an IRQ is raised when NULL is written to a trigger register, indicating the end of a control block chain. This reduces the number of interrupts to be serviced by the CPU when transferring a DMA chain of many small control blocks.
func (r *RegisterCh5ctrltrigType) GetIrqquiet() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh5ctrltrigFieldIrqquietMask) != 0
}

// SetIrqquiet In QUIET mode, the channel does not generate IRQs at the end of every transfer block. Instead, an IRQ is raised when NULL is written to a trigger register, indicating the end of a control block chain. This reduces the number of interrupts to be serviced by the CPU when transferring a DMA chain of many small control blocks.
func (r *RegisterCh5ctrltrigType) SetIrqquiet(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdfffff)|RegisterCh5ctrltrigFieldIrqquietMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdfffff)&^RegisterCh5ctrltrigFieldIrqquietMask)
	}
}

const (
	RegisterCh5ctrltrigFieldBswapShift = 22
	RegisterCh5ctrltrigFieldBswapMask  = 0x400000
)

// GetBswap Apply byte-swap transformation to DMA data. For byte data, this has no effect. For halfword data, the two bytes of each halfword are swapped. For word data, the four bytes of each word are swapped to reverse order.
func (r *RegisterCh5ctrltrigType) GetBswap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh5ctrltrigFieldBswapMask) != 0
}

// SetBswap Apply byte-swap transformation to DMA data. For byte data, this has no effect. For halfword data, the two bytes of each halfword are swapped. For word data, the four bytes of each word are swapped to reverse order.
func (r *RegisterCh5ctrltrigType) SetBswap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbfffff)|RegisterCh5ctrltrigFieldBswapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbfffff)&^RegisterCh5ctrltrigFieldBswapMask)
	}
}

const (
	RegisterCh5ctrltrigFieldSniffenShift = 23
	RegisterCh5ctrltrigFieldSniffenMask  = 0x800000
)

// GetSniffen If 1, this channel's data transfers are visible to the sniff hardware, and each transfer will advance the state of the checksum. This only applies if the sniff hardware is enabled, and has this channel selected. This allows checksum to be enabled or disabled on a per-control- block basis.
func (r *RegisterCh5ctrltrigType) GetSniffen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh5ctrltrigFieldSniffenMask) != 0
}

// SetSniffen If 1, this channel's data transfers are visible to the sniff hardware, and each transfer will advance the state of the checksum. This only applies if the sniff hardware is enabled, and has this channel selected. This allows checksum to be enabled or disabled on a per-control- block basis.
func (r *RegisterCh5ctrltrigType) SetSniffen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fffff)|RegisterCh5ctrltrigFieldSniffenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fffff)&^RegisterCh5ctrltrigFieldSniffenMask)
	}
}

const (
	RegisterCh5ctrltrigFieldBusyShift = 24
	RegisterCh5ctrltrigFieldBusyMask  = 0x1000000
)

// GetBusy This flag goes high when the channel starts a new transfer sequence, and low when the last transfer of that sequence completes. Clearing EN while BUSY is high pauses the channel, and BUSY will stay high while paused. To terminate a sequence early (and clear the BUSY flag), see CHAN_ABORT.
func (r *RegisterCh5ctrltrigType) GetBusy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh5ctrltrigFieldBusyMask) != 0
}

const (
	RegisterCh5ctrltrigFieldWriteerrorShift = 29
	RegisterCh5ctrltrigFieldWriteerrorMask  = 0x20000000
)

// GetWriteerror If 1, the channel received a write bus error. Write one to clear. WRITE_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 5 transfers later)
func (r *RegisterCh5ctrltrigType) GetWriteerror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh5ctrltrigFieldWriteerrorMask) != 0
}

// ClearWriteerror If 1, the channel received a write bus error. Write one to clear. WRITE_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 5 transfers later)
//
// ClearWriteerror clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCh5ctrltrigType) ClearWriteerror() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)|RegisterCh5ctrltrigFieldWriteerrorMask)
}

const (
	RegisterCh5ctrltrigFieldReaderrorShift = 30
	RegisterCh5ctrltrigFieldReaderrorMask  = 0x40000000
)

// GetReaderror If 1, the channel received a read bus error. Write one to clear. READ_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 3 transfers later)
func (r *RegisterCh5ctrltrigType) GetReaderror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh5ctrltrigFieldReaderrorMask) != 0
}

// ClearReaderror If 1, the channel received a read bus error. Write one to clear. READ_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 3 transfers later)
//
// ClearReaderror clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCh5ctrltrigType) ClearReaderror() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)|RegisterCh5ctrltrigFieldReaderrorMask)
}

const (
	RegisterCh5ctrltrigFieldAhberrorShift = 31
	RegisterCh5ctrltrigFieldAhberrorMask  = 0x80000000
)

// GetAhberror Logical OR of the READ_ERROR and WRITE_ERROR flags. The channel halts when it encounters any bus error, and always raises its channel IRQ flag.
func (r *RegisterCh5ctrltrigType) GetAhberror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh5ctrltrigFieldAhberrorMask) != 0
}

// RegisterCh5al1ctrlType Alias for channel 5 CTRL register
type RegisterCh5al1ctrlType uint32

func (r *RegisterCh5al1ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh5al1ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh5al1ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh5al1ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh5al1ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh5al1ctrlFieldCh5al1ctrlShift = 0
	RegisterCh5al1ctrlFieldCh5al1ctrlMask  = 0xffffffff
)

func (r *RegisterCh5al1ctrlType) GetCh5al1ctrl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh5al1ctrlFieldCh5al1ctrlMask) >> RegisterCh5al1ctrlFieldCh5al1ctrlShift)
}

func (r *RegisterCh5al1ctrlType) SetCh5al1ctrl(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh5al1ctrlFieldCh5al1ctrlMask)|(uint32(value)<<RegisterCh5al1ctrlFieldCh5al1ctrlShift))
}

// RegisterCh5al1readaddrType Alias for channel 5 READ_ADDR register
type RegisterCh5al1readaddrType uint32

func (r *RegisterCh5al1readaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh5al1readaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh5al1readaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh5al1readaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh5al1readaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh5al1readaddrFieldCh5al1readaddrShift = 0
	RegisterCh5al1readaddrFieldCh5al1readaddrMask  = 0xffffffff
)

func (r *RegisterCh5al1readaddrType) GetCh5al1readaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh5al1readaddrFieldCh5al1readaddrMask) >> RegisterCh5al1readaddrFieldCh5al1readaddrShift)
}

func (r *RegisterCh5al1readaddrType) SetCh5al1readaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh5al1readaddrFieldCh5al1readaddrMask)|(uint32(value)<<RegisterCh5al1readaddrFieldCh5al1readaddrShift))
}

// RegisterCh5al1writeaddrType Alias for channel 5 WRITE_ADDR register
type RegisterCh5al1writeaddrType uint32

func (r *RegisterCh5al1writeaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh5al1writeaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh5al1writeaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh5al1writeaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh5al1writeaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh5al1writeaddrFieldCh5al1writeaddrShift = 0
	RegisterCh5al1writeaddrFieldCh5al1writeaddrMask  = 0xffffffff
)

func (r *RegisterCh5al1writeaddrType) GetCh5al1writeaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh5al1writeaddrFieldCh5al1writeaddrMask) >> RegisterCh5al1writeaddrFieldCh5al1writeaddrShift)
}

func (r *RegisterCh5al1writeaddrType) SetCh5al1writeaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh5al1writeaddrFieldCh5al1writeaddrMask)|(uint32(value)<<RegisterCh5al1writeaddrFieldCh5al1writeaddrShift))
}

// RegisterCh5al1transcounttrigType Alias for channel 5 TRANS_COUNT register This is a trigger register (0xc). Writing a nonzero value will reload the channel counter and start the channel.
type RegisterCh5al1transcounttrigType uint32

func (r *RegisterCh5al1transcounttrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh5al1transcounttrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh5al1transcounttrigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh5al1transcounttrigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh5al1transcounttrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh5al1transcounttrigFieldCh5al1transcounttrigShift = 0
	RegisterCh5al1transcounttrigFieldCh5al1transcounttrigMask  = 0xffffffff
)

func (r *RegisterCh5al1transcounttrigType) GetCh5al1transcounttrig() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh5al1transcounttrigFieldCh5al1transcounttrigMask) >> RegisterCh5al1transcounttrigFieldCh5al1transcounttrigShift)
}

func (r *RegisterCh5al1transcounttrigType) SetCh5al1transcounttrig(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh5al1transcounttrigFieldCh5al1transcounttrigMask)|(uint32(value)<<RegisterCh5al1transcounttrigFieldCh5al1transcounttrigShift))
}

// RegisterCh5al2ctrlType Alias for channel 5 CTRL register
type RegisterCh5al2ctrlType uint32

func (r *RegisterCh5al2ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh5al2ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh5al2ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh5al2ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh5al2ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh5al2ctrlFieldCh5al2ctrlShift = 0
	RegisterCh5al2ctrlFieldCh5al2ctrlMask  = 0xffffffff
)

func (r *RegisterCh5al2ctrlType) GetCh5al2ctrl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh5al2ctrlFieldCh5al2ctrlMask) >> RegisterCh5al2ctrlFieldCh5al2ctrlShift)
}

func (r *RegisterCh5al2ctrlType) SetCh5al2ctrl(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh5al2ctrlFieldCh5al2ctrlMask)|(uint32(value)<<RegisterCh5al2ctrlFieldCh5al2ctrlShift))
}

// RegisterCh5al2transcountType Alias for channel 5 TRANS_COUNT register
type RegisterCh5al2transcountType uint32

func (r *RegisterCh5al2transcountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh5al2transcountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh5al2transcountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh5al2transcountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh5al2transcountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh5al2transcountFieldCh5al2transcountShift = 0
	RegisterCh5al2transcountFieldCh5al2transcountMask  = 0xffffffff
)

func (r *RegisterCh5al2transcountType) GetCh5al2transcount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh5al2transcountFieldCh5al2transcountMask) >> RegisterCh5al2transcountFieldCh5al2transcountShift)
}

func (r *RegisterCh5al2transcountType) SetCh5al2transcount(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh5al2transcountFieldCh5al2transcountMask)|(uint32(value)<<RegisterCh5al2transcountFieldCh5al2transcountShift))
}

// RegisterCh5al2readaddrType Alias for channel 5 READ_ADDR register
type RegisterCh5al2readaddrType uint32

func (r *RegisterCh5al2readaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh5al2readaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh5al2readaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh5al2readaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh5al2readaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh5al2readaddrFieldCh5al2readaddrShift = 0
	RegisterCh5al2readaddrFieldCh5al2readaddrMask  = 0xffffffff
)

func (r *RegisterCh5al2readaddrType) GetCh5al2readaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh5al2readaddrFieldCh5al2readaddrMask) >> RegisterCh5al2readaddrFieldCh5al2readaddrShift)
}

func (r *RegisterCh5al2readaddrType) SetCh5al2readaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh5al2readaddrFieldCh5al2readaddrMask)|(uint32(value)<<RegisterCh5al2readaddrFieldCh5al2readaddrShift))
}

// RegisterCh5al2writeaddrtrigType Alias for channel 5 WRITE_ADDR register This is a trigger register (0xc). Writing a nonzero value will reload the channel counter and start the channel.
type RegisterCh5al2writeaddrtrigType uint32

func (r *RegisterCh5al2writeaddrtrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh5al2writeaddrtrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh5al2writeaddrtrigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh5al2writeaddrtrigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh5al2writeaddrtrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh5al2writeaddrtrigFieldCh5al2writeaddrtrigShift = 0
	RegisterCh5al2writeaddrtrigFieldCh5al2writeaddrtrigMask  = 0xffffffff
)

func (r *RegisterCh5al2writeaddrtrigType) GetCh5al2writeaddrtrig() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh5al2writeaddrtrigFieldCh5al2writeaddrtrigMask) >> RegisterCh5al2writeaddrtrigFieldCh5al2writeaddrtrigShift)
}

func (r *RegisterCh5al2writeaddrtrigType) SetCh5al2writeaddrtrig(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh5al2writeaddrtrigFieldCh5al2writeaddrtrigMask)|(uint32(value)<<RegisterCh5al2writeaddrtrigFieldCh5al2writeaddrtrigShift))
}

// RegisterCh5al3ctrlType Alias for channel 5 CTRL register
type RegisterCh5al3ctrlType uint32

func (r *RegisterCh5al3ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh5al3ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh5al3ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh5al3ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh5al3ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh5al3ctrlFieldCh5al3ctrlShift = 0
	RegisterCh5al3ctrlFieldCh5al3ctrlMask  = 0xffffffff
)

func (r *RegisterCh5al3ctrlType) GetCh5al3ctrl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh5al3ctrlFieldCh5al3ctrlMask) >> RegisterCh5al3ctrlFieldCh5al3ctrlShift)
}

func (r *RegisterCh5al3ctrlType) SetCh5al3ctrl(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh5al3ctrlFieldCh5al3ctrlMask)|(uint32(value)<<RegisterCh5al3ctrlFieldCh5al3ctrlShift))
}

// RegisterCh5al3writeaddrType Alias for channel 5 WRITE_ADDR register
type RegisterCh5al3writeaddrType uint32

func (r *RegisterCh5al3writeaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh5al3writeaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh5al3writeaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh5al3writeaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh5al3writeaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh5al3writeaddrFieldCh5al3writeaddrShift = 0
	RegisterCh5al3writeaddrFieldCh5al3writeaddrMask  = 0xffffffff
)

func (r *RegisterCh5al3writeaddrType) GetCh5al3writeaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh5al3writeaddrFieldCh5al3writeaddrMask) >> RegisterCh5al3writeaddrFieldCh5al3writeaddrShift)
}

func (r *RegisterCh5al3writeaddrType) SetCh5al3writeaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh5al3writeaddrFieldCh5al3writeaddrMask)|(uint32(value)<<RegisterCh5al3writeaddrFieldCh5al3writeaddrShift))
}

// RegisterCh5al3transcountType Alias for channel 5 TRANS_COUNT register
type RegisterCh5al3transcountType uint32

func (r *RegisterCh5al3transcountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh5al3transcountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh5al3transcountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh5al3transcountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh5al3transcountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh5al3transcountFieldCh5al3transcountShift = 0
	RegisterCh5al3transcountFieldCh5al3transcountMask  = 0xffffffff
)

func (r *RegisterCh5al3transcountType) GetCh5al3transcount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh5al3transcountFieldCh5al3transcountMask) >> RegisterCh5al3transcountFieldCh5al3transcountShift)
}

func (r *RegisterCh5al3transcountType) SetCh5al3transcount(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh5al3transcountFieldCh5al3transcountMask)|(uint32(value)<<RegisterCh5al3transcountFieldCh5al3transcountShift))
}

// RegisterCh5al3readaddrtrigType Alias for channel 5 READ_ADDR register This is a trigger register (0xc). Writing a nonzero value will reload the channel counter and start the channel.
type RegisterCh5al3readaddrtrigType uint32

func (r *RegisterCh5al3readaddrtrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh5al3readaddrtrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh5al3readaddrtrigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh5al3readaddrtrigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh5al3readaddrtrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh5al3readaddrtrigFieldCh5al3readaddrtrigShift = 0
	RegisterCh5al3readaddrtrigFieldCh5al3readaddrtrigMask  = 0xffffffff
)

func (r *RegisterCh5al3readaddrtrigType) GetCh5al3readaddrtrig() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh5al3readaddrtrigFieldCh5al3readaddrtrigMask) >> RegisterCh5al3readaddrtrigFieldCh5al3readaddrtrigShift)
}

func (r *RegisterCh5al3readaddrtrigType) SetCh5al3readaddrtrig(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh5al3readaddrtrigFieldCh5al3readaddrtrigMask)|(uint32(value)<<RegisterCh5al3readaddrtrigFieldCh5al3readaddrtrigShift))
}

// RegisterCh6readaddrType DMA Channel 6 Read Address pointer
type RegisterCh6readaddrType uint32

func (r *RegisterCh6readaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh6readaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh6readaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh6readaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh6readaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh6readaddrFieldCh6readaddrShift = 0
	RegisterCh6readaddrFieldCh6readaddrMask  = 0xffffffff
)

// GetCh6readaddr This register updates automatically each time a read completes. The current value is the next address to be read by this channel.
func (r *RegisterCh6readaddrType) GetCh6readaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh6readaddrFieldCh6readaddrMask) >> RegisterCh6readaddrFieldCh6readaddrShift)
}

// SetCh6readaddr This register updates automatically each time a read completes. The current value is the next address to be read by this channel.
func (r *RegisterCh6readaddrType) SetCh6readaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh6readaddrFieldCh6readaddrMask)|(uint32(value)<<RegisterCh6readaddrFieldCh6readaddrShift))
}

// RegisterCh6writeaddrType DMA Channel 6 Write Address pointer
type RegisterCh6writeaddrType uint32

func (r *RegisterCh6writeaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh6writeaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh6writeaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh6writeaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh6writeaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh6writeaddrFieldCh6writeaddrShift = 0
	RegisterCh6writeaddrFieldCh6writeaddrMask  = 0xffffffff
)

// GetCh6writeaddr This register updates automatically each time a write completes. The current value is the next address to be written by this channel.
func (r *RegisterCh6writeaddrType) GetCh6writeaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh6writeaddrFieldCh6writeaddrMask) >> RegisterCh6writeaddrFieldCh6writeaddrShift)
}

// SetCh6writeaddr This register updates automatically each time a write completes. The current value is the next address to be written by this channel.
func (r *RegisterCh6writeaddrType) SetCh6writeaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh6writeaddrFieldCh6writeaddrMask)|(uint32(value)<<RegisterCh6writeaddrFieldCh6writeaddrShift))
}

// RegisterCh6transcountType DMA Channel 6 Transfer Count
type RegisterCh6transcountType uint32

func (r *RegisterCh6transcountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh6transcountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh6transcountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh6transcountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh6transcountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh6transcountFieldCh6transcountShift = 0
	RegisterCh6transcountFieldCh6transcountMask  = 0xffffffff
)

// GetCh6transcount Program the number of bus transfers a channel will perform before halting. Note that, if transfers are larger than one byte in size, this is not equal to the number of bytes transferred (see CTRL_DATA_SIZE). When the channel is active, reading this register shows the number of transfers remaining, updating automatically each time a write transfer completes. Writing this register sets the RELOAD value for the transfer counter. Each time this channel is triggered, the RELOAD value is copied into the live transfer counter. The channel can be started multiple times, and will perform the same number of transfers each time, as programmed by most recent write. The RELOAD value can be observed at CHx_DBG_TCR. If TRANS_COUNT is used as a trigger, the written value is used immediately as the length of the new transfer sequence, as well as being written to RELOAD.
func (r *RegisterCh6transcountType) GetCh6transcount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh6transcountFieldCh6transcountMask) >> RegisterCh6transcountFieldCh6transcountShift)
}

// SetCh6transcount Program the number of bus transfers a channel will perform before halting. Note that, if transfers are larger than one byte in size, this is not equal to the number of bytes transferred (see CTRL_DATA_SIZE). When the channel is active, reading this register shows the number of transfers remaining, updating automatically each time a write transfer completes. Writing this register sets the RELOAD value for the transfer counter. Each time this channel is triggered, the RELOAD value is copied into the live transfer counter. The channel can be started multiple times, and will perform the same number of transfers each time, as programmed by most recent write. The RELOAD value can be observed at CHx_DBG_TCR. If TRANS_COUNT is used as a trigger, the written value is used immediately as the length of the new transfer sequence, as well as being written to RELOAD.
func (r *RegisterCh6transcountType) SetCh6transcount(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh6transcountFieldCh6transcountMask)|(uint32(value)<<RegisterCh6transcountFieldCh6transcountShift))
}

// RegisterCh6ctrltrigType DMA Channel 6 Control and Status
type RegisterCh6ctrltrigType uint32

func (r *RegisterCh6ctrltrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh6ctrltrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCh6ctrltrigType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCh6ctrltrigType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)&^mask)
}

func (r *RegisterCh6ctrltrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh6ctrltrigFieldEnShift = 0
	RegisterCh6ctrltrigFieldEnMask  = 0x1
)

// GetEn DMA Channel Enable. When 1, the channel will respond to triggering events, which will cause it to become BUSY and start transferring data. When 0, the channel will ignore triggers, stop issuing transfers, and pause the current transfer sequence (i.e. BUSY will remain high if already high)
func (r *RegisterCh6ctrltrigType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh6ctrltrigFieldEnMask) != 0
}

// SetEn DMA Channel Enable. When 1, the channel will respond to triggering events, which will cause it to become BUSY and start transferring data. When 0, the channel will ignore triggers, stop issuing transfers, and pause the current transfer sequence (i.e. BUSY will remain high if already high)
func (r *RegisterCh6ctrltrigType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffe)|RegisterCh6ctrltrigFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffe)&^RegisterCh6ctrltrigFieldEnMask)
	}
}

const (
	RegisterCh6ctrltrigFieldHighpriorityShift = 1
	RegisterCh6ctrltrigFieldHighpriorityMask  = 0x2
)

// GetHighpriority HIGH_PRIORITY gives a channel preferential treatment in issue scheduling: in each scheduling round, all high priority channels are considered first, and then only a single low priority channel, before returning to the high priority channels. This only affects the order in which the DMA schedules channels. The DMA's bus priority is not changed. If the DMA is not saturated then a low priority channel will see no loss of throughput.
func (r *RegisterCh6ctrltrigType) GetHighpriority() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh6ctrltrigFieldHighpriorityMask) != 0
}

// SetHighpriority HIGH_PRIORITY gives a channel preferential treatment in issue scheduling: in each scheduling round, all high priority channels are considered first, and then only a single low priority channel, before returning to the high priority channels. This only affects the order in which the DMA schedules channels. The DMA's bus priority is not changed. If the DMA is not saturated then a low priority channel will see no loss of throughput.
func (r *RegisterCh6ctrltrigType) SetHighpriority(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffd)|RegisterCh6ctrltrigFieldHighpriorityMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffd)&^RegisterCh6ctrltrigFieldHighpriorityMask)
	}
}

type RegisterCh6ctrltrigFieldData_sizeEnumType uint8

const (
	RegisterCh6ctrltrigFieldDatasizeEnumSize_byte     RegisterCh6ctrltrigFieldData_sizeEnumType = 0x0
	RegisterCh6ctrltrigFieldDatasizeEnumSize_halfword RegisterCh6ctrltrigFieldData_sizeEnumType = 0x1
	RegisterCh6ctrltrigFieldDatasizeEnumSize_word     RegisterCh6ctrltrigFieldData_sizeEnumType = 0x2

	RegisterCh6ctrltrigFieldDatasizeShift = 2
	RegisterCh6ctrltrigFieldDatasizeMask  = 0xc
)

// GetDatasize Set the size of each bus transfer (byte/halfword/word). READ_ADDR and WRITE_ADDR advance by this amount (1/2/4 bytes) with each transfer.
func (r *RegisterCh6ctrltrigType) GetDatasize() RegisterCh6ctrltrigFieldData_sizeEnumType {
	return RegisterCh6ctrltrigFieldData_sizeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh6ctrltrigFieldDatasizeMask) >> RegisterCh6ctrltrigFieldDatasizeShift)
}

// SetDatasize Set the size of each bus transfer (byte/halfword/word). READ_ADDR and WRITE_ADDR advance by this amount (1/2/4 bytes) with each transfer.
func (r *RegisterCh6ctrltrigType) SetDatasize(value RegisterCh6ctrltrigFieldData_sizeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffff3)|(uint32(value)<<RegisterCh6ctrltrigFieldDatasizeShift))
}

const (
	RegisterCh6ctrltrigFieldIncrreadShift = 4
	RegisterCh6ctrltrigFieldIncrreadMask  = 0x10
)

// GetIncrread If 1, the read address increments with each transfer. If 0, each read is directed to the same, initial address. Generally this should be disabled for peripheral-to-memory transfers.
func (r *RegisterCh6ctrltrigType) GetIncrread() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh6ctrltrigFieldIncrreadMask) != 0
}

// SetIncrread If 1, the read address increments with each transfer. If 0, each read is directed to the same, initial address. Generally this should be disabled for peripheral-to-memory transfers.
func (r *RegisterCh6ctrltrigType) SetIncrread(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffef)|RegisterCh6ctrltrigFieldIncrreadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffef)&^RegisterCh6ctrltrigFieldIncrreadMask)
	}
}

const (
	RegisterCh6ctrltrigFieldIncrwriteShift = 5
	RegisterCh6ctrltrigFieldIncrwriteMask  = 0x20
)

// GetIncrwrite If 1, the write address increments with each transfer. If 0, each write is directed to the same, initial address. Generally this should be disabled for memory-to-peripheral transfers.
func (r *RegisterCh6ctrltrigType) GetIncrwrite() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh6ctrltrigFieldIncrwriteMask) != 0
}

// SetIncrwrite If 1, the write address increments with each transfer. If 0, each write is directed to the same, initial address. Generally this should be disabled for memory-to-peripheral transfers.
func (r *RegisterCh6ctrltrigType) SetIncrwrite(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffdf)|RegisterCh6ctrltrigFieldIncrwriteMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffdf)&^RegisterCh6ctrltrigFieldIncrwriteMask)
	}
}

type RegisterCh6ctrltrigFieldRing_sizeEnumType uint8

const (
	RegisterCh6ctrltrigFieldRingsizeEnumRing_none RegisterCh6ctrltrigFieldRing_sizeEnumType = 0x0

	RegisterCh6ctrltrigFieldRingsizeShift = 6
	RegisterCh6ctrltrigFieldRingsizeMask  = 0x3c0
)

// GetRingsize Size of address wrap region. If 0, don't wrap. For values n > 0, only the lower n bits of the address will change. This wraps the address on a (1 << n) byte boundary, facilitating access to naturally-aligned ring buffers. Ring sizes between 2 and 32768 bytes are possible. This can apply to either read or write addresses, based on value of RING_SEL.
func (r *RegisterCh6ctrltrigType) GetRingsize() RegisterCh6ctrltrigFieldRing_sizeEnumType {
	return RegisterCh6ctrltrigFieldRing_sizeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh6ctrltrigFieldRingsizeMask) >> RegisterCh6ctrltrigFieldRingsizeShift)
}

// SetRingsize Size of address wrap region. If 0, don't wrap. For values n > 0, only the lower n bits of the address will change. This wraps the address on a (1 << n) byte boundary, facilitating access to naturally-aligned ring buffers. Ring sizes between 2 and 32768 bytes are possible. This can apply to either read or write addresses, based on value of RING_SEL.
func (r *RegisterCh6ctrltrigType) SetRingsize(value RegisterCh6ctrltrigFieldRing_sizeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffc3f)|(uint32(value)<<RegisterCh6ctrltrigFieldRingsizeShift))
}

const (
	RegisterCh6ctrltrigFieldRingselShift = 10
	RegisterCh6ctrltrigFieldRingselMask  = 0x400
)

// GetRingsel Select whether RING_SIZE applies to read or write addresses. If 0, read addresses are wrapped on a (1 << RING_SIZE) boundary. If 1, write addresses are wrapped.
func (r *RegisterCh6ctrltrigType) GetRingsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh6ctrltrigFieldRingselMask) != 0
}

// SetRingsel Select whether RING_SIZE applies to read or write addresses. If 0, read addresses are wrapped on a (1 << RING_SIZE) boundary. If 1, write addresses are wrapped.
func (r *RegisterCh6ctrltrigType) SetRingsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffbff)|RegisterCh6ctrltrigFieldRingselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffbff)&^RegisterCh6ctrltrigFieldRingselMask)
	}
}

const (
	RegisterCh6ctrltrigFieldChaintoShift = 11
	RegisterCh6ctrltrigFieldChaintoMask  = 0x7800
)

// GetChainto When this channel completes, it will trigger the channel indicated by CHAIN_TO. Disable by setting CHAIN_TO = _(this channel)_.
func (r *RegisterCh6ctrltrigType) GetChainto() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh6ctrltrigFieldChaintoMask) >> RegisterCh6ctrltrigFieldChaintoShift)
}

// SetChainto When this channel completes, it will trigger the channel indicated by CHAIN_TO. Disable by setting CHAIN_TO = _(this channel)_.
func (r *RegisterCh6ctrltrigType) SetChainto(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xff87ff)|(uint32(value)<<RegisterCh6ctrltrigFieldChaintoShift))
}

type RegisterCh6ctrltrigFieldTreq_selEnumType uint8

const (
	// RegisterCh6ctrltrigFieldTreqselEnumPio0_tx0 Select PIO0's TX FIFO 0 as TREQ
	RegisterCh6ctrltrigFieldTreqselEnumPio0_tx0 RegisterCh6ctrltrigFieldTreq_selEnumType = 0x0

	// RegisterCh6ctrltrigFieldTreqselEnumPio0_tx1 Select PIO0's TX FIFO 1 as TREQ
	RegisterCh6ctrltrigFieldTreqselEnumPio0_tx1 RegisterCh6ctrltrigFieldTreq_selEnumType = 0x1

	// RegisterCh6ctrltrigFieldTreqselEnumPio0_tx2 Select PIO0's TX FIFO 2 as TREQ
	RegisterCh6ctrltrigFieldTreqselEnumPio0_tx2 RegisterCh6ctrltrigFieldTreq_selEnumType = 0x2

	// RegisterCh6ctrltrigFieldTreqselEnumPio0_tx3 Select PIO0's TX FIFO 3 as TREQ
	RegisterCh6ctrltrigFieldTreqselEnumPio0_tx3 RegisterCh6ctrltrigFieldTreq_selEnumType = 0x3

	// RegisterCh6ctrltrigFieldTreqselEnumPio0_rx0 Select PIO0's RX FIFO 0 as TREQ
	RegisterCh6ctrltrigFieldTreqselEnumPio0_rx0 RegisterCh6ctrltrigFieldTreq_selEnumType = 0x4

	// RegisterCh6ctrltrigFieldTreqselEnumPio0_rx1 Select PIO0's RX FIFO 1 as TREQ
	RegisterCh6ctrltrigFieldTreqselEnumPio0_rx1 RegisterCh6ctrltrigFieldTreq_selEnumType = 0x5

	// RegisterCh6ctrltrigFieldTreqselEnumPio0_rx2 Select PIO0's RX FIFO 2 as TREQ
	RegisterCh6ctrltrigFieldTreqselEnumPio0_rx2 RegisterCh6ctrltrigFieldTreq_selEnumType = 0x6

	// RegisterCh6ctrltrigFieldTreqselEnumPio0_rx3 Select PIO0's RX FIFO 3 as TREQ
	RegisterCh6ctrltrigFieldTreqselEnumPio0_rx3 RegisterCh6ctrltrigFieldTreq_selEnumType = 0x7

	// RegisterCh6ctrltrigFieldTreqselEnumPio1_tx0 Select PIO1's TX FIFO 0 as TREQ
	RegisterCh6ctrltrigFieldTreqselEnumPio1_tx0 RegisterCh6ctrltrigFieldTreq_selEnumType = 0x8

	// RegisterCh6ctrltrigFieldTreqselEnumPio1_tx1 Select PIO1's TX FIFO 1 as TREQ
	RegisterCh6ctrltrigFieldTreqselEnumPio1_tx1 RegisterCh6ctrltrigFieldTreq_selEnumType = 0x9

	// RegisterCh6ctrltrigFieldTreqselEnumPio1_tx2 Select PIO1's TX FIFO 2 as TREQ
	RegisterCh6ctrltrigFieldTreqselEnumPio1_tx2 RegisterCh6ctrltrigFieldTreq_selEnumType = 0xa

	// RegisterCh6ctrltrigFieldTreqselEnumPio1_tx3 Select PIO1's TX FIFO 3 as TREQ
	RegisterCh6ctrltrigFieldTreqselEnumPio1_tx3 RegisterCh6ctrltrigFieldTreq_selEnumType = 0xb

	// RegisterCh6ctrltrigFieldTreqselEnumPio1_rx0 Select PIO1's RX FIFO 0 as TREQ
	RegisterCh6ctrltrigFieldTreqselEnumPio1_rx0 RegisterCh6ctrltrigFieldTreq_selEnumType = 0xc

	// RegisterCh6ctrltrigFieldTreqselEnumPio1_rx1 Select PIO1's RX FIFO 1 as TREQ
	RegisterCh6ctrltrigFieldTreqselEnumPio1_rx1 RegisterCh6ctrltrigFieldTreq_selEnumType = 0xd

	// RegisterCh6ctrltrigFieldTreqselEnumPio1_rx2 Select PIO1's RX FIFO 2 as TREQ
	RegisterCh6ctrltrigFieldTreqselEnumPio1_rx2 RegisterCh6ctrltrigFieldTreq_selEnumType = 0xe

	// RegisterCh6ctrltrigFieldTreqselEnumPio1_rx3 Select PIO1's RX FIFO 3 as TREQ
	RegisterCh6ctrltrigFieldTreqselEnumPio1_rx3 RegisterCh6ctrltrigFieldTreq_selEnumType = 0xf

	// RegisterCh6ctrltrigFieldTreqselEnumSpi0_tx Select SPI0's TX FIFO as TREQ
	RegisterCh6ctrltrigFieldTreqselEnumSpi0_tx RegisterCh6ctrltrigFieldTreq_selEnumType = 0x10

	// RegisterCh6ctrltrigFieldTreqselEnumSpi0_rx Select SPI0's RX FIFO as TREQ
	RegisterCh6ctrltrigFieldTreqselEnumSpi0_rx RegisterCh6ctrltrigFieldTreq_selEnumType = 0x11

	// RegisterCh6ctrltrigFieldTreqselEnumSpi1_tx Select SPI1's TX FIFO as TREQ
	RegisterCh6ctrltrigFieldTreqselEnumSpi1_tx RegisterCh6ctrltrigFieldTreq_selEnumType = 0x12

	// RegisterCh6ctrltrigFieldTreqselEnumSpi1_rx Select SPI1's RX FIFO as TREQ
	RegisterCh6ctrltrigFieldTreqselEnumSpi1_rx RegisterCh6ctrltrigFieldTreq_selEnumType = 0x13

	// RegisterCh6ctrltrigFieldTreqselEnumUart0_tx Select UART0's TX FIFO as TREQ
	RegisterCh6ctrltrigFieldTreqselEnumUart0_tx RegisterCh6ctrltrigFieldTreq_selEnumType = 0x14

	// RegisterCh6ctrltrigFieldTreqselEnumUart0_rx Select UART0's RX FIFO as TREQ
	RegisterCh6ctrltrigFieldTreqselEnumUart0_rx RegisterCh6ctrltrigFieldTreq_selEnumType = 0x15

	// RegisterCh6ctrltrigFieldTreqselEnumUart1_tx Select UART1's TX FIFO as TREQ
	RegisterCh6ctrltrigFieldTreqselEnumUart1_tx RegisterCh6ctrltrigFieldTreq_selEnumType = 0x16

	// RegisterCh6ctrltrigFieldTreqselEnumUart1_rx Select UART1's RX FIFO as TREQ
	RegisterCh6ctrltrigFieldTreqselEnumUart1_rx RegisterCh6ctrltrigFieldTreq_selEnumType = 0x17

	// RegisterCh6ctrltrigFieldTreqselEnumPwm_wrap0 Select PWM Counter 0's Wrap Value as TREQ
	RegisterCh6ctrltrigFieldTreqselEnumPwm_wrap0 RegisterCh6ctrltrigFieldTreq_selEnumType = 0x18

	// RegisterCh6ctrltrigFieldTreqselEnumPwm_wrap1 Select PWM Counter 1's Wrap Value as TREQ
	RegisterCh6ctrltrigFieldTreqselEnumPwm_wrap1 RegisterCh6ctrltrigFieldTreq_selEnumType = 0x19

	// RegisterCh6ctrltrigFieldTreqselEnumPwm_wrap2 Select PWM Counter 2's Wrap Value as TREQ
	RegisterCh6ctrltrigFieldTreqselEnumPwm_wrap2 RegisterCh6ctrltrigFieldTreq_selEnumType = 0x1a

	// RegisterCh6ctrltrigFieldTreqselEnumPwm_wrap3 Select PWM Counter 3's Wrap Value as TREQ
	RegisterCh6ctrltrigFieldTreqselEnumPwm_wrap3 RegisterCh6ctrltrigFieldTreq_selEnumType = 0x1b

	// RegisterCh6ctrltrigFieldTreqselEnumPwm_wrap4 Select PWM Counter 4's Wrap Value as TREQ
	RegisterCh6ctrltrigFieldTreqselEnumPwm_wrap4 RegisterCh6ctrltrigFieldTreq_selEnumType = 0x1c

	// RegisterCh6ctrltrigFieldTreqselEnumPwm_wrap5 Select PWM Counter 5's Wrap Value as TREQ
	RegisterCh6ctrltrigFieldTreqselEnumPwm_wrap5 RegisterCh6ctrltrigFieldTreq_selEnumType = 0x1d

	// RegisterCh6ctrltrigFieldTreqselEnumPwm_wrap6 Select PWM Counter 6's Wrap Value as TREQ
	RegisterCh6ctrltrigFieldTreqselEnumPwm_wrap6 RegisterCh6ctrltrigFieldTreq_selEnumType = 0x1e

	// RegisterCh6ctrltrigFieldTreqselEnumPwm_wrap7 Select PWM Counter 7's Wrap Value as TREQ
	RegisterCh6ctrltrigFieldTreqselEnumPwm_wrap7 RegisterCh6ctrltrigFieldTreq_selEnumType = 0x1f

	// RegisterCh6ctrltrigFieldTreqselEnumI2c0_tx Select I2C0's TX FIFO as TREQ
	RegisterCh6ctrltrigFieldTreqselEnumI2c0_tx RegisterCh6ctrltrigFieldTreq_selEnumType = 0x20

	// RegisterCh6ctrltrigFieldTreqselEnumI2c0_rx Select I2C0's RX FIFO as TREQ
	RegisterCh6ctrltrigFieldTreqselEnumI2c0_rx RegisterCh6ctrltrigFieldTreq_selEnumType = 0x21

	// RegisterCh6ctrltrigFieldTreqselEnumI2c1_tx Select I2C1's TX FIFO as TREQ
	RegisterCh6ctrltrigFieldTreqselEnumI2c1_tx RegisterCh6ctrltrigFieldTreq_selEnumType = 0x22

	// RegisterCh6ctrltrigFieldTreqselEnumI2c1_rx Select I2C1's RX FIFO as TREQ
	RegisterCh6ctrltrigFieldTreqselEnumI2c1_rx RegisterCh6ctrltrigFieldTreq_selEnumType = 0x23

	// RegisterCh6ctrltrigFieldTreqselEnumAdc Select the ADC as TREQ
	RegisterCh6ctrltrigFieldTreqselEnumAdc RegisterCh6ctrltrigFieldTreq_selEnumType = 0x24

	// RegisterCh6ctrltrigFieldTreqselEnumXip_stream Select the XIP Streaming FIFO as TREQ
	RegisterCh6ctrltrigFieldTreqselEnumXip_stream RegisterCh6ctrltrigFieldTreq_selEnumType = 0x25

	// RegisterCh6ctrltrigFieldTreqselEnumXip_ssitx Select the XIP SSI TX FIFO as TREQ
	RegisterCh6ctrltrigFieldTreqselEnumXip_ssitx RegisterCh6ctrltrigFieldTreq_selEnumType = 0x26

	// RegisterCh6ctrltrigFieldTreqselEnumXip_ssirx Select the XIP SSI RX FIFO as TREQ
	RegisterCh6ctrltrigFieldTreqselEnumXip_ssirx RegisterCh6ctrltrigFieldTreq_selEnumType = 0x27

	// RegisterCh6ctrltrigFieldTreqselEnumTimer0 Select Timer 0 as TREQ
	RegisterCh6ctrltrigFieldTreqselEnumTimer0 RegisterCh6ctrltrigFieldTreq_selEnumType = 0x3b

	// RegisterCh6ctrltrigFieldTreqselEnumTimer1 Select Timer 1 as TREQ
	RegisterCh6ctrltrigFieldTreqselEnumTimer1 RegisterCh6ctrltrigFieldTreq_selEnumType = 0x3c

	// RegisterCh6ctrltrigFieldTreqselEnumTimer2 Select Timer 2 as TREQ (Optional)
	RegisterCh6ctrltrigFieldTreqselEnumTimer2 RegisterCh6ctrltrigFieldTreq_selEnumType = 0x3d

	// RegisterCh6ctrltrigFieldTreqselEnumTimer3 Select Timer 3 as TREQ (Optional)
	RegisterCh6ctrltrigFieldTreqselEnumTimer3 RegisterCh6ctrltrigFieldTreq_selEnumType = 0x3e

	// RegisterCh6ctrltrigFieldTreqselEnumPermanent Permanent request, for unpaced transfers.
	RegisterCh6ctrltrigFieldTreqselEnumPermanent RegisterCh6ctrltrigFieldTreq_selEnumType = 0x3f

	RegisterCh6ctrltrigFieldTreqselShift = 15
	RegisterCh6ctrltrigFieldTreqselMask  = 0x1f8000
)

// GetTreqsel Select a Transfer Request signal. The channel uses the transfer request signal to pace its data transfer rate. Sources for TREQ signals are internal (TIMERS) or external (DREQ, a Data Request from the system). 0x0 to 0x3a -> select DREQ n as TREQ
func (r *RegisterCh6ctrltrigType) GetTreqsel() RegisterCh6ctrltrigFieldTreq_selEnumType {
	return RegisterCh6ctrltrigFieldTreq_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh6ctrltrigFieldTreqselMask) >> RegisterCh6ctrltrigFieldTreqselShift)
}

// SetTreqsel Select a Transfer Request signal. The channel uses the transfer request signal to pace its data transfer rate. Sources for TREQ signals are internal (TIMERS) or external (DREQ, a Data Request from the system). 0x0 to 0x3a -> select DREQ n as TREQ
func (r *RegisterCh6ctrltrigType) SetTreqsel(value RegisterCh6ctrltrigFieldTreq_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xe07fff)|(uint32(value)<<RegisterCh6ctrltrigFieldTreqselShift))
}

const (
	RegisterCh6ctrltrigFieldIrqquietShift = 21
	RegisterCh6ctrltrigFieldIrqquietMask  = 0x200000
)

// GetIrqquiet In QUIET mode, the channel does not generate IRQs at the end of every transfer block. Instead, an IRQ is raised when NULL is written to a trigger register, indicating the end of a control block chain. This reduces the number of interrupts to be serviced by the CPU when transferring a DMA chain of many small control blocks.
func (r *RegisterCh6ctrltrigType) GetIrqquiet() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh6ctrltrigFieldIrqquietMask) != 0
}

// SetIrqquiet In QUIET mode, the channel does not generate IRQs at the end of every transfer block. Instead, an IRQ is raised when NULL is written to a trigger register, indicating the end of a control block chain. This reduces the number of interrupts to be serviced by the CPU when transferring a DMA chain of many small control blocks.
func (r *RegisterCh6ctrltrigType) SetIrqquiet(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdfffff)|RegisterCh6ctrltrigFieldIrqquietMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdfffff)&^RegisterCh6ctrltrigFieldIrqquietMask)
	}
}

const (
	RegisterCh6ctrltrigFieldBswapShift = 22
	RegisterCh6ctrltrigFieldBswapMask  = 0x400000
)

// GetBswap Apply byte-swap transformation to DMA data. For byte data, this has no effect. For halfword data, the two bytes of each halfword are swapped. For word data, the four bytes of each word are swapped to reverse order.
func (r *RegisterCh6ctrltrigType) GetBswap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh6ctrltrigFieldBswapMask) != 0
}

// SetBswap Apply byte-swap transformation to DMA data. For byte data, this has no effect. For halfword data, the two bytes of each halfword are swapped. For word data, the four bytes of each word are swapped to reverse order.
func (r *RegisterCh6ctrltrigType) SetBswap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbfffff)|RegisterCh6ctrltrigFieldBswapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbfffff)&^RegisterCh6ctrltrigFieldBswapMask)
	}
}

const (
	RegisterCh6ctrltrigFieldSniffenShift = 23
	RegisterCh6ctrltrigFieldSniffenMask  = 0x800000
)

// GetSniffen If 1, this channel's data transfers are visible to the sniff hardware, and each transfer will advance the state of the checksum. This only applies if the sniff hardware is enabled, and has this channel selected. This allows checksum to be enabled or disabled on a per-control- block basis.
func (r *RegisterCh6ctrltrigType) GetSniffen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh6ctrltrigFieldSniffenMask) != 0
}

// SetSniffen If 1, this channel's data transfers are visible to the sniff hardware, and each transfer will advance the state of the checksum. This only applies if the sniff hardware is enabled, and has this channel selected. This allows checksum to be enabled or disabled on a per-control- block basis.
func (r *RegisterCh6ctrltrigType) SetSniffen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fffff)|RegisterCh6ctrltrigFieldSniffenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fffff)&^RegisterCh6ctrltrigFieldSniffenMask)
	}
}

const (
	RegisterCh6ctrltrigFieldBusyShift = 24
	RegisterCh6ctrltrigFieldBusyMask  = 0x1000000
)

// GetBusy This flag goes high when the channel starts a new transfer sequence, and low when the last transfer of that sequence completes. Clearing EN while BUSY is high pauses the channel, and BUSY will stay high while paused. To terminate a sequence early (and clear the BUSY flag), see CHAN_ABORT.
func (r *RegisterCh6ctrltrigType) GetBusy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh6ctrltrigFieldBusyMask) != 0
}

const (
	RegisterCh6ctrltrigFieldWriteerrorShift = 29
	RegisterCh6ctrltrigFieldWriteerrorMask  = 0x20000000
)

// GetWriteerror If 1, the channel received a write bus error. Write one to clear. WRITE_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 5 transfers later)
func (r *RegisterCh6ctrltrigType) GetWriteerror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh6ctrltrigFieldWriteerrorMask) != 0
}

// ClearWriteerror If 1, the channel received a write bus error. Write one to clear. WRITE_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 5 transfers later)
//
// ClearWriteerror clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCh6ctrltrigType) ClearWriteerror() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)|RegisterCh6ctrltrigFieldWriteerrorMask)
}

const (
	RegisterCh6ctrltrigFieldReaderrorShift = 30
	RegisterCh6ctrltrigFieldReaderrorMask  = 0x40000000
)

// GetReaderror If 1, the channel received a read bus error. Write one to clear. READ_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 3 transfers later)
func (r *RegisterCh6ctrltrigType) GetReaderror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh6ctrltrigFieldReaderrorMask) != 0
}

// ClearReaderror If 1, the channel received a read bus error. Write one to clear. READ_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 3 transfers later)
//
// ClearReaderror clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCh6ctrltrigType) ClearReaderror() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)|RegisterCh6ctrltrigFieldReaderrorMask)
}

const (
	RegisterCh6ctrltrigFieldAhberrorShift = 31
	RegisterCh6ctrltrigFieldAhberrorMask  = 0x80000000
)

// GetAhberror Logical OR of the READ_ERROR and WRITE_ERROR flags. The channel halts when it encounters any bus error, and always raises its channel IRQ flag.
func (r *RegisterCh6ctrltrigType) GetAhberror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh6ctrltrigFieldAhberrorMask) != 0
}

// RegisterCh6al1ctrlType Alias for channel 6 CTRL register
type RegisterCh6al1ctrlType uint32

func (r *RegisterCh6al1ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh6al1ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh6al1ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh6al1ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh6al1ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh6al1ctrlFieldCh6al1ctrlShift = 0
	RegisterCh6al1ctrlFieldCh6al1ctrlMask  = 0xffffffff
)

func (r *RegisterCh6al1ctrlType) GetCh6al1ctrl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh6al1ctrlFieldCh6al1ctrlMask) >> RegisterCh6al1ctrlFieldCh6al1ctrlShift)
}

func (r *RegisterCh6al1ctrlType) SetCh6al1ctrl(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh6al1ctrlFieldCh6al1ctrlMask)|(uint32(value)<<RegisterCh6al1ctrlFieldCh6al1ctrlShift))
}

// RegisterCh6al1readaddrType Alias for channel 6 READ_ADDR register
type RegisterCh6al1readaddrType uint32

func (r *RegisterCh6al1readaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh6al1readaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh6al1readaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh6al1readaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh6al1readaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh6al1readaddrFieldCh6al1readaddrShift = 0
	RegisterCh6al1readaddrFieldCh6al1readaddrMask  = 0xffffffff
)

func (r *RegisterCh6al1readaddrType) GetCh6al1readaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh6al1readaddrFieldCh6al1readaddrMask) >> RegisterCh6al1readaddrFieldCh6al1readaddrShift)
}

func (r *RegisterCh6al1readaddrType) SetCh6al1readaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh6al1readaddrFieldCh6al1readaddrMask)|(uint32(value)<<RegisterCh6al1readaddrFieldCh6al1readaddrShift))
}

// RegisterCh6al1writeaddrType Alias for channel 6 WRITE_ADDR register
type RegisterCh6al1writeaddrType uint32

func (r *RegisterCh6al1writeaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh6al1writeaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh6al1writeaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh6al1writeaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh6al1writeaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh6al1writeaddrFieldCh6al1writeaddrShift = 0
	RegisterCh6al1writeaddrFieldCh6al1writeaddrMask  = 0xffffffff
)

func (r *RegisterCh6al1writeaddrType) GetCh6al1writeaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh6al1writeaddrFieldCh6al1writeaddrMask) >> RegisterCh6al1writeaddrFieldCh6al1writeaddrShift)
}

func (r *RegisterCh6al1writeaddrType) SetCh6al1writeaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh6al1writeaddrFieldCh6al1writeaddrMask)|(uint32(value)<<RegisterCh6al1writeaddrFieldCh6al1writeaddrShift))
}

// RegisterCh6al1transcounttrigType Alias for channel 6 TRANS_COUNT register This is a trigger register (0xc). Writing a nonzero value will reload the channel counter and start the channel.
type RegisterCh6al1transcounttrigType uint32

func (r *RegisterCh6al1transcounttrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh6al1transcounttrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh6al1transcounttrigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh6al1transcounttrigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh6al1transcounttrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh6al1transcounttrigFieldCh6al1transcounttrigShift = 0
	RegisterCh6al1transcounttrigFieldCh6al1transcounttrigMask  = 0xffffffff
)

func (r *RegisterCh6al1transcounttrigType) GetCh6al1transcounttrig() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh6al1transcounttrigFieldCh6al1transcounttrigMask) >> RegisterCh6al1transcounttrigFieldCh6al1transcounttrigShift)
}

func (r *RegisterCh6al1transcounttrigType) SetCh6al1transcounttrig(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh6al1transcounttrigFieldCh6al1transcounttrigMask)|(uint32(value)<<RegisterCh6al1transcounttrigFieldCh6al1transcounttrigShift))
}

// RegisterCh6al2ctrlType Alias for channel 6 CTRL register
type RegisterCh6al2ctrlType uint32

func (r *RegisterCh6al2ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh6al2ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh6al2ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh6al2ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh6al2ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh6al2ctrlFieldCh6al2ctrlShift = 0
	RegisterCh6al2ctrlFieldCh6al2ctrlMask  = 0xffffffff
)

func (r *RegisterCh6al2ctrlType) GetCh6al2ctrl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh6al2ctrlFieldCh6al2ctrlMask) >> RegisterCh6al2ctrlFieldCh6al2ctrlShift)
}

func (r *RegisterCh6al2ctrlType) SetCh6al2ctrl(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh6al2ctrlFieldCh6al2ctrlMask)|(uint32(value)<<RegisterCh6al2ctrlFieldCh6al2ctrlShift))
}

// RegisterCh6al2transcountType Alias for channel 6 TRANS_COUNT register
type RegisterCh6al2transcountType uint32

func (r *RegisterCh6al2transcountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh6al2transcountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh6al2transcountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh6al2transcountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh6al2transcountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh6al2transcountFieldCh6al2transcountShift = 0
	RegisterCh6al2transcountFieldCh6al2transcountMask  = 0xffffffff
)

func (r *RegisterCh6al2transcountType) GetCh6al2transcount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh6al2transcountFieldCh6al2transcountMask) >> RegisterCh6al2transcountFieldCh6al2transcountShift)
}

func (r *RegisterCh6al2transcountType) SetCh6al2transcount(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh6al2transcountFieldCh6al2transcountMask)|(uint32(value)<<RegisterCh6al2transcountFieldCh6al2transcountShift))
}

// RegisterCh6al2readaddrType Alias for channel 6 READ_ADDR register
type RegisterCh6al2readaddrType uint32

func (r *RegisterCh6al2readaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh6al2readaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh6al2readaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh6al2readaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh6al2readaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh6al2readaddrFieldCh6al2readaddrShift = 0
	RegisterCh6al2readaddrFieldCh6al2readaddrMask  = 0xffffffff
)

func (r *RegisterCh6al2readaddrType) GetCh6al2readaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh6al2readaddrFieldCh6al2readaddrMask) >> RegisterCh6al2readaddrFieldCh6al2readaddrShift)
}

func (r *RegisterCh6al2readaddrType) SetCh6al2readaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh6al2readaddrFieldCh6al2readaddrMask)|(uint32(value)<<RegisterCh6al2readaddrFieldCh6al2readaddrShift))
}

// RegisterCh6al2writeaddrtrigType Alias for channel 6 WRITE_ADDR register This is a trigger register (0xc). Writing a nonzero value will reload the channel counter and start the channel.
type RegisterCh6al2writeaddrtrigType uint32

func (r *RegisterCh6al2writeaddrtrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh6al2writeaddrtrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh6al2writeaddrtrigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh6al2writeaddrtrigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh6al2writeaddrtrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh6al2writeaddrtrigFieldCh6al2writeaddrtrigShift = 0
	RegisterCh6al2writeaddrtrigFieldCh6al2writeaddrtrigMask  = 0xffffffff
)

func (r *RegisterCh6al2writeaddrtrigType) GetCh6al2writeaddrtrig() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh6al2writeaddrtrigFieldCh6al2writeaddrtrigMask) >> RegisterCh6al2writeaddrtrigFieldCh6al2writeaddrtrigShift)
}

func (r *RegisterCh6al2writeaddrtrigType) SetCh6al2writeaddrtrig(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh6al2writeaddrtrigFieldCh6al2writeaddrtrigMask)|(uint32(value)<<RegisterCh6al2writeaddrtrigFieldCh6al2writeaddrtrigShift))
}

// RegisterCh6al3ctrlType Alias for channel 6 CTRL register
type RegisterCh6al3ctrlType uint32

func (r *RegisterCh6al3ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh6al3ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh6al3ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh6al3ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh6al3ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh6al3ctrlFieldCh6al3ctrlShift = 0
	RegisterCh6al3ctrlFieldCh6al3ctrlMask  = 0xffffffff
)

func (r *RegisterCh6al3ctrlType) GetCh6al3ctrl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh6al3ctrlFieldCh6al3ctrlMask) >> RegisterCh6al3ctrlFieldCh6al3ctrlShift)
}

func (r *RegisterCh6al3ctrlType) SetCh6al3ctrl(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh6al3ctrlFieldCh6al3ctrlMask)|(uint32(value)<<RegisterCh6al3ctrlFieldCh6al3ctrlShift))
}

// RegisterCh6al3writeaddrType Alias for channel 6 WRITE_ADDR register
type RegisterCh6al3writeaddrType uint32

func (r *RegisterCh6al3writeaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh6al3writeaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh6al3writeaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh6al3writeaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh6al3writeaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh6al3writeaddrFieldCh6al3writeaddrShift = 0
	RegisterCh6al3writeaddrFieldCh6al3writeaddrMask  = 0xffffffff
)

func (r *RegisterCh6al3writeaddrType) GetCh6al3writeaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh6al3writeaddrFieldCh6al3writeaddrMask) >> RegisterCh6al3writeaddrFieldCh6al3writeaddrShift)
}

func (r *RegisterCh6al3writeaddrType) SetCh6al3writeaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh6al3writeaddrFieldCh6al3writeaddrMask)|(uint32(value)<<RegisterCh6al3writeaddrFieldCh6al3writeaddrShift))
}

// RegisterCh6al3transcountType Alias for channel 6 TRANS_COUNT register
type RegisterCh6al3transcountType uint32

func (r *RegisterCh6al3transcountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh6al3transcountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh6al3transcountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh6al3transcountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh6al3transcountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh6al3transcountFieldCh6al3transcountShift = 0
	RegisterCh6al3transcountFieldCh6al3transcountMask  = 0xffffffff
)

func (r *RegisterCh6al3transcountType) GetCh6al3transcount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh6al3transcountFieldCh6al3transcountMask) >> RegisterCh6al3transcountFieldCh6al3transcountShift)
}

func (r *RegisterCh6al3transcountType) SetCh6al3transcount(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh6al3transcountFieldCh6al3transcountMask)|(uint32(value)<<RegisterCh6al3transcountFieldCh6al3transcountShift))
}

// RegisterCh6al3readaddrtrigType Alias for channel 6 READ_ADDR register This is a trigger register (0xc). Writing a nonzero value will reload the channel counter and start the channel.
type RegisterCh6al3readaddrtrigType uint32

func (r *RegisterCh6al3readaddrtrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh6al3readaddrtrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh6al3readaddrtrigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh6al3readaddrtrigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh6al3readaddrtrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh6al3readaddrtrigFieldCh6al3readaddrtrigShift = 0
	RegisterCh6al3readaddrtrigFieldCh6al3readaddrtrigMask  = 0xffffffff
)

func (r *RegisterCh6al3readaddrtrigType) GetCh6al3readaddrtrig() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh6al3readaddrtrigFieldCh6al3readaddrtrigMask) >> RegisterCh6al3readaddrtrigFieldCh6al3readaddrtrigShift)
}

func (r *RegisterCh6al3readaddrtrigType) SetCh6al3readaddrtrig(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh6al3readaddrtrigFieldCh6al3readaddrtrigMask)|(uint32(value)<<RegisterCh6al3readaddrtrigFieldCh6al3readaddrtrigShift))
}

// RegisterCh7readaddrType DMA Channel 7 Read Address pointer
type RegisterCh7readaddrType uint32

func (r *RegisterCh7readaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh7readaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh7readaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh7readaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh7readaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh7readaddrFieldCh7readaddrShift = 0
	RegisterCh7readaddrFieldCh7readaddrMask  = 0xffffffff
)

// GetCh7readaddr This register updates automatically each time a read completes. The current value is the next address to be read by this channel.
func (r *RegisterCh7readaddrType) GetCh7readaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh7readaddrFieldCh7readaddrMask) >> RegisterCh7readaddrFieldCh7readaddrShift)
}

// SetCh7readaddr This register updates automatically each time a read completes. The current value is the next address to be read by this channel.
func (r *RegisterCh7readaddrType) SetCh7readaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh7readaddrFieldCh7readaddrMask)|(uint32(value)<<RegisterCh7readaddrFieldCh7readaddrShift))
}

// RegisterCh7writeaddrType DMA Channel 7 Write Address pointer
type RegisterCh7writeaddrType uint32

func (r *RegisterCh7writeaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh7writeaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh7writeaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh7writeaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh7writeaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh7writeaddrFieldCh7writeaddrShift = 0
	RegisterCh7writeaddrFieldCh7writeaddrMask  = 0xffffffff
)

// GetCh7writeaddr This register updates automatically each time a write completes. The current value is the next address to be written by this channel.
func (r *RegisterCh7writeaddrType) GetCh7writeaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh7writeaddrFieldCh7writeaddrMask) >> RegisterCh7writeaddrFieldCh7writeaddrShift)
}

// SetCh7writeaddr This register updates automatically each time a write completes. The current value is the next address to be written by this channel.
func (r *RegisterCh7writeaddrType) SetCh7writeaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh7writeaddrFieldCh7writeaddrMask)|(uint32(value)<<RegisterCh7writeaddrFieldCh7writeaddrShift))
}

// RegisterCh7transcountType DMA Channel 7 Transfer Count
type RegisterCh7transcountType uint32

func (r *RegisterCh7transcountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh7transcountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh7transcountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh7transcountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh7transcountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh7transcountFieldCh7transcountShift = 0
	RegisterCh7transcountFieldCh7transcountMask  = 0xffffffff
)

// GetCh7transcount Program the number of bus transfers a channel will perform before halting. Note that, if transfers are larger than one byte in size, this is not equal to the number of bytes transferred (see CTRL_DATA_SIZE). When the channel is active, reading this register shows the number of transfers remaining, updating automatically each time a write transfer completes. Writing this register sets the RELOAD value for the transfer counter. Each time this channel is triggered, the RELOAD value is copied into the live transfer counter. The channel can be started multiple times, and will perform the same number of transfers each time, as programmed by most recent write. The RELOAD value can be observed at CHx_DBG_TCR. If TRANS_COUNT is used as a trigger, the written value is used immediately as the length of the new transfer sequence, as well as being written to RELOAD.
func (r *RegisterCh7transcountType) GetCh7transcount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh7transcountFieldCh7transcountMask) >> RegisterCh7transcountFieldCh7transcountShift)
}

// SetCh7transcount Program the number of bus transfers a channel will perform before halting. Note that, if transfers are larger than one byte in size, this is not equal to the number of bytes transferred (see CTRL_DATA_SIZE). When the channel is active, reading this register shows the number of transfers remaining, updating automatically each time a write transfer completes. Writing this register sets the RELOAD value for the transfer counter. Each time this channel is triggered, the RELOAD value is copied into the live transfer counter. The channel can be started multiple times, and will perform the same number of transfers each time, as programmed by most recent write. The RELOAD value can be observed at CHx_DBG_TCR. If TRANS_COUNT is used as a trigger, the written value is used immediately as the length of the new transfer sequence, as well as being written to RELOAD.
func (r *RegisterCh7transcountType) SetCh7transcount(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh7transcountFieldCh7transcountMask)|(uint32(value)<<RegisterCh7transcountFieldCh7transcountShift))
}

// RegisterCh7ctrltrigType DMA Channel 7 Control and Status
type RegisterCh7ctrltrigType uint32

func (r *RegisterCh7ctrltrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh7ctrltrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCh7ctrltrigType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCh7ctrltrigType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)&^mask)
}

func (r *RegisterCh7ctrltrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh7ctrltrigFieldEnShift = 0
	RegisterCh7ctrltrigFieldEnMask  = 0x1
)

// GetEn DMA Channel Enable. When 1, the channel will respond to triggering events, which will cause it to become BUSY and start transferring data. When 0, the channel will ignore triggers, stop issuing transfers, and pause the current transfer sequence (i.e. BUSY will remain high if already high)
func (r *RegisterCh7ctrltrigType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh7ctrltrigFieldEnMask) != 0
}

// SetEn DMA Channel Enable. When 1, the channel will respond to triggering events, which will cause it to become BUSY and start transferring data. When 0, the channel will ignore triggers, stop issuing transfers, and pause the current transfer sequence (i.e. BUSY will remain high if already high)
func (r *RegisterCh7ctrltrigType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffe)|RegisterCh7ctrltrigFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffe)&^RegisterCh7ctrltrigFieldEnMask)
	}
}

const (
	RegisterCh7ctrltrigFieldHighpriorityShift = 1
	RegisterCh7ctrltrigFieldHighpriorityMask  = 0x2
)

// GetHighpriority HIGH_PRIORITY gives a channel preferential treatment in issue scheduling: in each scheduling round, all high priority channels are considered first, and then only a single low priority channel, before returning to the high priority channels. This only affects the order in which the DMA schedules channels. The DMA's bus priority is not changed. If the DMA is not saturated then a low priority channel will see no loss of throughput.
func (r *RegisterCh7ctrltrigType) GetHighpriority() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh7ctrltrigFieldHighpriorityMask) != 0
}

// SetHighpriority HIGH_PRIORITY gives a channel preferential treatment in issue scheduling: in each scheduling round, all high priority channels are considered first, and then only a single low priority channel, before returning to the high priority channels. This only affects the order in which the DMA schedules channels. The DMA's bus priority is not changed. If the DMA is not saturated then a low priority channel will see no loss of throughput.
func (r *RegisterCh7ctrltrigType) SetHighpriority(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffd)|RegisterCh7ctrltrigFieldHighpriorityMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffd)&^RegisterCh7ctrltrigFieldHighpriorityMask)
	}
}

type RegisterCh7ctrltrigFieldData_sizeEnumType uint8

const (
	RegisterCh7ctrltrigFieldDatasizeEnumSize_byte     RegisterCh7ctrltrigFieldData_sizeEnumType = 0x0
	RegisterCh7ctrltrigFieldDatasizeEnumSize_halfword RegisterCh7ctrltrigFieldData_sizeEnumType = 0x1
	RegisterCh7ctrltrigFieldDatasizeEnumSize_word     RegisterCh7ctrltrigFieldData_sizeEnumType = 0x2

	RegisterCh7ctrltrigFieldDatasizeShift = 2
	RegisterCh7ctrltrigFieldDatasizeMask  = 0xc
)

// GetDatasize Set the size of each bus transfer (byte/halfword/word). READ_ADDR and WRITE_ADDR advance by this amount (1/2/4 bytes) with each transfer.
func (r *RegisterCh7ctrltrigType) GetDatasize() RegisterCh7ctrltrigFieldData_sizeEnumType {
	return RegisterCh7ctrltrigFieldData_sizeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh7ctrltrigFieldDatasizeMask) >> RegisterCh7ctrltrigFieldDatasizeShift)
}

// SetDatasize Set the size of each bus transfer (byte/halfword/word). READ_ADDR and WRITE_ADDR advance by this amount (1/2/4 bytes) with each transfer.
func (r *RegisterCh7ctrltrigType) SetDatasize(value RegisterCh7ctrltrigFieldData_sizeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffff3)|(uint32(value)<<RegisterCh7ctrltrigFieldDatasizeShift))
}

const (
	RegisterCh7ctrltrigFieldIncrreadShift = 4
	RegisterCh7ctrltrigFieldIncrreadMask  = 0x10
)

// GetIncrread If 1, the read address increments with each transfer. If 0, each read is directed to the same, initial address. Generally this should be disabled for peripheral-to-memory transfers.
func (r *RegisterCh7ctrltrigType) GetIncrread() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh7ctrltrigFieldIncrreadMask) != 0
}

// SetIncrread If 1, the read address increments with each transfer. If 0, each read is directed to the same, initial address. Generally this should be disabled for peripheral-to-memory transfers.
func (r *RegisterCh7ctrltrigType) SetIncrread(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffef)|RegisterCh7ctrltrigFieldIncrreadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffef)&^RegisterCh7ctrltrigFieldIncrreadMask)
	}
}

const (
	RegisterCh7ctrltrigFieldIncrwriteShift = 5
	RegisterCh7ctrltrigFieldIncrwriteMask  = 0x20
)

// GetIncrwrite If 1, the write address increments with each transfer. If 0, each write is directed to the same, initial address. Generally this should be disabled for memory-to-peripheral transfers.
func (r *RegisterCh7ctrltrigType) GetIncrwrite() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh7ctrltrigFieldIncrwriteMask) != 0
}

// SetIncrwrite If 1, the write address increments with each transfer. If 0, each write is directed to the same, initial address. Generally this should be disabled for memory-to-peripheral transfers.
func (r *RegisterCh7ctrltrigType) SetIncrwrite(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffdf)|RegisterCh7ctrltrigFieldIncrwriteMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffdf)&^RegisterCh7ctrltrigFieldIncrwriteMask)
	}
}

type RegisterCh7ctrltrigFieldRing_sizeEnumType uint8

const (
	RegisterCh7ctrltrigFieldRingsizeEnumRing_none RegisterCh7ctrltrigFieldRing_sizeEnumType = 0x0

	RegisterCh7ctrltrigFieldRingsizeShift = 6
	RegisterCh7ctrltrigFieldRingsizeMask  = 0x3c0
)

// GetRingsize Size of address wrap region. If 0, don't wrap. For values n > 0, only the lower n bits of the address will change. This wraps the address on a (1 << n) byte boundary, facilitating access to naturally-aligned ring buffers. Ring sizes between 2 and 32768 bytes are possible. This can apply to either read or write addresses, based on value of RING_SEL.
func (r *RegisterCh7ctrltrigType) GetRingsize() RegisterCh7ctrltrigFieldRing_sizeEnumType {
	return RegisterCh7ctrltrigFieldRing_sizeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh7ctrltrigFieldRingsizeMask) >> RegisterCh7ctrltrigFieldRingsizeShift)
}

// SetRingsize Size of address wrap region. If 0, don't wrap. For values n > 0, only the lower n bits of the address will change. This wraps the address on a (1 << n) byte boundary, facilitating access to naturally-aligned ring buffers. Ring sizes between 2 and 32768 bytes are possible. This can apply to either read or write addresses, based on value of RING_SEL.
func (r *RegisterCh7ctrltrigType) SetRingsize(value RegisterCh7ctrltrigFieldRing_sizeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffc3f)|(uint32(value)<<RegisterCh7ctrltrigFieldRingsizeShift))
}

const (
	RegisterCh7ctrltrigFieldRingselShift = 10
	RegisterCh7ctrltrigFieldRingselMask  = 0x400
)

// GetRingsel Select whether RING_SIZE applies to read or write addresses. If 0, read addresses are wrapped on a (1 << RING_SIZE) boundary. If 1, write addresses are wrapped.
func (r *RegisterCh7ctrltrigType) GetRingsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh7ctrltrigFieldRingselMask) != 0
}

// SetRingsel Select whether RING_SIZE applies to read or write addresses. If 0, read addresses are wrapped on a (1 << RING_SIZE) boundary. If 1, write addresses are wrapped.
func (r *RegisterCh7ctrltrigType) SetRingsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffbff)|RegisterCh7ctrltrigFieldRingselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffbff)&^RegisterCh7ctrltrigFieldRingselMask)
	}
}

const (
	RegisterCh7ctrltrigFieldChaintoShift = 11
	RegisterCh7ctrltrigFieldChaintoMask  = 0x7800
)

// GetChainto When this channel completes, it will trigger the channel indicated by CHAIN_TO. Disable by setting CHAIN_TO = _(this channel)_.
func (r *RegisterCh7ctrltrigType) GetChainto() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh7ctrltrigFieldChaintoMask) >> RegisterCh7ctrltrigFieldChaintoShift)
}

// SetChainto When this channel completes, it will trigger the channel indicated by CHAIN_TO. Disable by setting CHAIN_TO = _(this channel)_.
func (r *RegisterCh7ctrltrigType) SetChainto(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xff87ff)|(uint32(value)<<RegisterCh7ctrltrigFieldChaintoShift))
}

type RegisterCh7ctrltrigFieldTreq_selEnumType uint8

const (
	// RegisterCh7ctrltrigFieldTreqselEnumPio0_tx0 Select PIO0's TX FIFO 0 as TREQ
	RegisterCh7ctrltrigFieldTreqselEnumPio0_tx0 RegisterCh7ctrltrigFieldTreq_selEnumType = 0x0

	// RegisterCh7ctrltrigFieldTreqselEnumPio0_tx1 Select PIO0's TX FIFO 1 as TREQ
	RegisterCh7ctrltrigFieldTreqselEnumPio0_tx1 RegisterCh7ctrltrigFieldTreq_selEnumType = 0x1

	// RegisterCh7ctrltrigFieldTreqselEnumPio0_tx2 Select PIO0's TX FIFO 2 as TREQ
	RegisterCh7ctrltrigFieldTreqselEnumPio0_tx2 RegisterCh7ctrltrigFieldTreq_selEnumType = 0x2

	// RegisterCh7ctrltrigFieldTreqselEnumPio0_tx3 Select PIO0's TX FIFO 3 as TREQ
	RegisterCh7ctrltrigFieldTreqselEnumPio0_tx3 RegisterCh7ctrltrigFieldTreq_selEnumType = 0x3

	// RegisterCh7ctrltrigFieldTreqselEnumPio0_rx0 Select PIO0's RX FIFO 0 as TREQ
	RegisterCh7ctrltrigFieldTreqselEnumPio0_rx0 RegisterCh7ctrltrigFieldTreq_selEnumType = 0x4

	// RegisterCh7ctrltrigFieldTreqselEnumPio0_rx1 Select PIO0's RX FIFO 1 as TREQ
	RegisterCh7ctrltrigFieldTreqselEnumPio0_rx1 RegisterCh7ctrltrigFieldTreq_selEnumType = 0x5

	// RegisterCh7ctrltrigFieldTreqselEnumPio0_rx2 Select PIO0's RX FIFO 2 as TREQ
	RegisterCh7ctrltrigFieldTreqselEnumPio0_rx2 RegisterCh7ctrltrigFieldTreq_selEnumType = 0x6

	// RegisterCh7ctrltrigFieldTreqselEnumPio0_rx3 Select PIO0's RX FIFO 3 as TREQ
	RegisterCh7ctrltrigFieldTreqselEnumPio0_rx3 RegisterCh7ctrltrigFieldTreq_selEnumType = 0x7

	// RegisterCh7ctrltrigFieldTreqselEnumPio1_tx0 Select PIO1's TX FIFO 0 as TREQ
	RegisterCh7ctrltrigFieldTreqselEnumPio1_tx0 RegisterCh7ctrltrigFieldTreq_selEnumType = 0x8

	// RegisterCh7ctrltrigFieldTreqselEnumPio1_tx1 Select PIO1's TX FIFO 1 as TREQ
	RegisterCh7ctrltrigFieldTreqselEnumPio1_tx1 RegisterCh7ctrltrigFieldTreq_selEnumType = 0x9

	// RegisterCh7ctrltrigFieldTreqselEnumPio1_tx2 Select PIO1's TX FIFO 2 as TREQ
	RegisterCh7ctrltrigFieldTreqselEnumPio1_tx2 RegisterCh7ctrltrigFieldTreq_selEnumType = 0xa

	// RegisterCh7ctrltrigFieldTreqselEnumPio1_tx3 Select PIO1's TX FIFO 3 as TREQ
	RegisterCh7ctrltrigFieldTreqselEnumPio1_tx3 RegisterCh7ctrltrigFieldTreq_selEnumType = 0xb

	// RegisterCh7ctrltrigFieldTreqselEnumPio1_rx0 Select PIO1's RX FIFO 0 as TREQ
	RegisterCh7ctrltrigFieldTreqselEnumPio1_rx0 RegisterCh7ctrltrigFieldTreq_selEnumType = 0xc

	// RegisterCh7ctrltrigFieldTreqselEnumPio1_rx1 Select PIO1's RX FIFO 1 as TREQ
	RegisterCh7ctrltrigFieldTreqselEnumPio1_rx1 RegisterCh7ctrltrigFieldTreq_selEnumType = 0xd

	// RegisterCh7ctrltrigFieldTreqselEnumPio1_rx2 Select PIO1's RX FIFO 2 as TREQ
	RegisterCh7ctrltrigFieldTreqselEnumPio1_rx2 RegisterCh7ctrltrigFieldTreq_selEnumType = 0xe

	// RegisterCh7ctrltrigFieldTreqselEnumPio1_rx3 Select PIO1's RX FIFO 3 as TREQ
	RegisterCh7ctrltrigFieldTreqselEnumPio1_rx3 RegisterCh7ctrltrigFieldTreq_selEnumType = 0xf

	// RegisterCh7ctrltrigFieldTreqselEnumSpi0_tx Select SPI0's TX FIFO as TREQ
	RegisterCh7ctrltrigFieldTreqselEnumSpi0_tx RegisterCh7ctrltrigFieldTreq_selEnumType = 0x10

	// RegisterCh7ctrltrigFieldTreqselEnumSpi0_rx Select SPI0's RX FIFO as TREQ
	RegisterCh7ctrltrigFieldTreqselEnumSpi0_rx RegisterCh7ctrltrigFieldTreq_selEnumType = 0x11

	// RegisterCh7ctrltrigFieldTreqselEnumSpi1_tx Select SPI1's TX FIFO as TREQ
	RegisterCh7ctrltrigFieldTreqselEnumSpi1_tx RegisterCh7ctrltrigFieldTreq_selEnumType = 0x12

	// RegisterCh7ctrltrigFieldTreqselEnumSpi1_rx Select SPI1's RX FIFO as TREQ
	RegisterCh7ctrltrigFieldTreqselEnumSpi1_rx RegisterCh7ctrltrigFieldTreq_selEnumType = 0x13

	// RegisterCh7ctrltrigFieldTreqselEnumUart0_tx Select UART0's TX FIFO as TREQ
	RegisterCh7ctrltrigFieldTreqselEnumUart0_tx RegisterCh7ctrltrigFieldTreq_selEnumType = 0x14

	// RegisterCh7ctrltrigFieldTreqselEnumUart0_rx Select UART0's RX FIFO as TREQ
	RegisterCh7ctrltrigFieldTreqselEnumUart0_rx RegisterCh7ctrltrigFieldTreq_selEnumType = 0x15

	// RegisterCh7ctrltrigFieldTreqselEnumUart1_tx Select UART1's TX FIFO as TREQ
	RegisterCh7ctrltrigFieldTreqselEnumUart1_tx RegisterCh7ctrltrigFieldTreq_selEnumType = 0x16

	// RegisterCh7ctrltrigFieldTreqselEnumUart1_rx Select UART1's RX FIFO as TREQ
	RegisterCh7ctrltrigFieldTreqselEnumUart1_rx RegisterCh7ctrltrigFieldTreq_selEnumType = 0x17

	// RegisterCh7ctrltrigFieldTreqselEnumPwm_wrap0 Select PWM Counter 0's Wrap Value as TREQ
	RegisterCh7ctrltrigFieldTreqselEnumPwm_wrap0 RegisterCh7ctrltrigFieldTreq_selEnumType = 0x18

	// RegisterCh7ctrltrigFieldTreqselEnumPwm_wrap1 Select PWM Counter 1's Wrap Value as TREQ
	RegisterCh7ctrltrigFieldTreqselEnumPwm_wrap1 RegisterCh7ctrltrigFieldTreq_selEnumType = 0x19

	// RegisterCh7ctrltrigFieldTreqselEnumPwm_wrap2 Select PWM Counter 2's Wrap Value as TREQ
	RegisterCh7ctrltrigFieldTreqselEnumPwm_wrap2 RegisterCh7ctrltrigFieldTreq_selEnumType = 0x1a

	// RegisterCh7ctrltrigFieldTreqselEnumPwm_wrap3 Select PWM Counter 3's Wrap Value as TREQ
	RegisterCh7ctrltrigFieldTreqselEnumPwm_wrap3 RegisterCh7ctrltrigFieldTreq_selEnumType = 0x1b

	// RegisterCh7ctrltrigFieldTreqselEnumPwm_wrap4 Select PWM Counter 4's Wrap Value as TREQ
	RegisterCh7ctrltrigFieldTreqselEnumPwm_wrap4 RegisterCh7ctrltrigFieldTreq_selEnumType = 0x1c

	// RegisterCh7ctrltrigFieldTreqselEnumPwm_wrap5 Select PWM Counter 5's Wrap Value as TREQ
	RegisterCh7ctrltrigFieldTreqselEnumPwm_wrap5 RegisterCh7ctrltrigFieldTreq_selEnumType = 0x1d

	// RegisterCh7ctrltrigFieldTreqselEnumPwm_wrap6 Select PWM Counter 6's Wrap Value as TREQ
	RegisterCh7ctrltrigFieldTreqselEnumPwm_wrap6 RegisterCh7ctrltrigFieldTreq_selEnumType = 0x1e

	// RegisterCh7ctrltrigFieldTreqselEnumPwm_wrap7 Select PWM Counter 7's Wrap Value as TREQ
	RegisterCh7ctrltrigFieldTreqselEnumPwm_wrap7 RegisterCh7ctrltrigFieldTreq_selEnumType = 0x1f

	// RegisterCh7ctrltrigFieldTreqselEnumI2c0_tx Select I2C0's TX FIFO as TREQ
	RegisterCh7ctrltrigFieldTreqselEnumI2c0_tx RegisterCh7ctrltrigFieldTreq_selEnumType = 0x20

	// RegisterCh7ctrltrigFieldTreqselEnumI2c0_rx Select I2C0's RX FIFO as TREQ
	RegisterCh7ctrltrigFieldTreqselEnumI2c0_rx RegisterCh7ctrltrigFieldTreq_selEnumType = 0x21

	// RegisterCh7ctrltrigFieldTreqselEnumI2c1_tx Select I2C1's TX FIFO as TREQ
	RegisterCh7ctrltrigFieldTreqselEnumI2c1_tx RegisterCh7ctrltrigFieldTreq_selEnumType = 0x22

	// RegisterCh7ctrltrigFieldTreqselEnumI2c1_rx Select I2C1's RX FIFO as TREQ
	RegisterCh7ctrltrigFieldTreqselEnumI2c1_rx RegisterCh7ctrltrigFieldTreq_selEnumType = 0x23

	// RegisterCh7ctrltrigFieldTreqselEnumAdc Select the ADC as TREQ
	RegisterCh7ctrltrigFieldTreqselEnumAdc RegisterCh7ctrltrigFieldTreq_selEnumType = 0x24

	// RegisterCh7ctrltrigFieldTreqselEnumXip_stream Select the XIP Streaming FIFO as TREQ
	RegisterCh7ctrltrigFieldTreqselEnumXip_stream RegisterCh7ctrltrigFieldTreq_selEnumType = 0x25

	// RegisterCh7ctrltrigFieldTreqselEnumXip_ssitx Select the XIP SSI TX FIFO as TREQ
	RegisterCh7ctrltrigFieldTreqselEnumXip_ssitx RegisterCh7ctrltrigFieldTreq_selEnumType = 0x26

	// RegisterCh7ctrltrigFieldTreqselEnumXip_ssirx Select the XIP SSI RX FIFO as TREQ
	RegisterCh7ctrltrigFieldTreqselEnumXip_ssirx RegisterCh7ctrltrigFieldTreq_selEnumType = 0x27

	// RegisterCh7ctrltrigFieldTreqselEnumTimer0 Select Timer 0 as TREQ
	RegisterCh7ctrltrigFieldTreqselEnumTimer0 RegisterCh7ctrltrigFieldTreq_selEnumType = 0x3b

	// RegisterCh7ctrltrigFieldTreqselEnumTimer1 Select Timer 1 as TREQ
	RegisterCh7ctrltrigFieldTreqselEnumTimer1 RegisterCh7ctrltrigFieldTreq_selEnumType = 0x3c

	// RegisterCh7ctrltrigFieldTreqselEnumTimer2 Select Timer 2 as TREQ (Optional)
	RegisterCh7ctrltrigFieldTreqselEnumTimer2 RegisterCh7ctrltrigFieldTreq_selEnumType = 0x3d

	// RegisterCh7ctrltrigFieldTreqselEnumTimer3 Select Timer 3 as TREQ (Optional)
	RegisterCh7ctrltrigFieldTreqselEnumTimer3 RegisterCh7ctrltrigFieldTreq_selEnumType = 0x3e

	// RegisterCh7ctrltrigFieldTreqselEnumPermanent Permanent request, for unpaced transfers.
	RegisterCh7ctrltrigFieldTreqselEnumPermanent RegisterCh7ctrltrigFieldTreq_selEnumType = 0x3f

	RegisterCh7ctrltrigFieldTreqselShift = 15
	RegisterCh7ctrltrigFieldTreqselMask  = 0x1f8000
)

// GetTreqsel Select a Transfer Request signal. The channel uses the transfer request signal to pace its data transfer rate. Sources for TREQ signals are internal (TIMERS) or external (DREQ, a Data Request from the system). 0x0 to 0x3a -> select DREQ n as TREQ
func (r *RegisterCh7ctrltrigType) GetTreqsel() RegisterCh7ctrltrigFieldTreq_selEnumType {
	return RegisterCh7ctrltrigFieldTreq_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh7ctrltrigFieldTreqselMask) >> RegisterCh7ctrltrigFieldTreqselShift)
}

// SetTreqsel Select a Transfer Request signal. The channel uses the transfer request signal to pace its data transfer rate. Sources for TREQ signals are internal (TIMERS) or external (DREQ, a Data Request from the system). 0x0 to 0x3a -> select DREQ n as TREQ
func (r *RegisterCh7ctrltrigType) SetTreqsel(value RegisterCh7ctrltrigFieldTreq_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xe07fff)|(uint32(value)<<RegisterCh7ctrltrigFieldTreqselShift))
}

const (
	RegisterCh7ctrltrigFieldIrqquietShift = 21
	RegisterCh7ctrltrigFieldIrqquietMask  = 0x200000
)

// GetIrqquiet In QUIET mode, the channel does not generate IRQs at the end of every transfer block. Instead, an IRQ is raised when NULL is written to a trigger register, indicating the end of a control block chain. This reduces the number of interrupts to be serviced by the CPU when transferring a DMA chain of many small control blocks.
func (r *RegisterCh7ctrltrigType) GetIrqquiet() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh7ctrltrigFieldIrqquietMask) != 0
}

// SetIrqquiet In QUIET mode, the channel does not generate IRQs at the end of every transfer block. Instead, an IRQ is raised when NULL is written to a trigger register, indicating the end of a control block chain. This reduces the number of interrupts to be serviced by the CPU when transferring a DMA chain of many small control blocks.
func (r *RegisterCh7ctrltrigType) SetIrqquiet(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdfffff)|RegisterCh7ctrltrigFieldIrqquietMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdfffff)&^RegisterCh7ctrltrigFieldIrqquietMask)
	}
}

const (
	RegisterCh7ctrltrigFieldBswapShift = 22
	RegisterCh7ctrltrigFieldBswapMask  = 0x400000
)

// GetBswap Apply byte-swap transformation to DMA data. For byte data, this has no effect. For halfword data, the two bytes of each halfword are swapped. For word data, the four bytes of each word are swapped to reverse order.
func (r *RegisterCh7ctrltrigType) GetBswap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh7ctrltrigFieldBswapMask) != 0
}

// SetBswap Apply byte-swap transformation to DMA data. For byte data, this has no effect. For halfword data, the two bytes of each halfword are swapped. For word data, the four bytes of each word are swapped to reverse order.
func (r *RegisterCh7ctrltrigType) SetBswap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbfffff)|RegisterCh7ctrltrigFieldBswapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbfffff)&^RegisterCh7ctrltrigFieldBswapMask)
	}
}

const (
	RegisterCh7ctrltrigFieldSniffenShift = 23
	RegisterCh7ctrltrigFieldSniffenMask  = 0x800000
)

// GetSniffen If 1, this channel's data transfers are visible to the sniff hardware, and each transfer will advance the state of the checksum. This only applies if the sniff hardware is enabled, and has this channel selected. This allows checksum to be enabled or disabled on a per-control- block basis.
func (r *RegisterCh7ctrltrigType) GetSniffen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh7ctrltrigFieldSniffenMask) != 0
}

// SetSniffen If 1, this channel's data transfers are visible to the sniff hardware, and each transfer will advance the state of the checksum. This only applies if the sniff hardware is enabled, and has this channel selected. This allows checksum to be enabled or disabled on a per-control- block basis.
func (r *RegisterCh7ctrltrigType) SetSniffen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fffff)|RegisterCh7ctrltrigFieldSniffenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fffff)&^RegisterCh7ctrltrigFieldSniffenMask)
	}
}

const (
	RegisterCh7ctrltrigFieldBusyShift = 24
	RegisterCh7ctrltrigFieldBusyMask  = 0x1000000
)

// GetBusy This flag goes high when the channel starts a new transfer sequence, and low when the last transfer of that sequence completes. Clearing EN while BUSY is high pauses the channel, and BUSY will stay high while paused. To terminate a sequence early (and clear the BUSY flag), see CHAN_ABORT.
func (r *RegisterCh7ctrltrigType) GetBusy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh7ctrltrigFieldBusyMask) != 0
}

const (
	RegisterCh7ctrltrigFieldWriteerrorShift = 29
	RegisterCh7ctrltrigFieldWriteerrorMask  = 0x20000000
)

// GetWriteerror If 1, the channel received a write bus error. Write one to clear. WRITE_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 5 transfers later)
func (r *RegisterCh7ctrltrigType) GetWriteerror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh7ctrltrigFieldWriteerrorMask) != 0
}

// ClearWriteerror If 1, the channel received a write bus error. Write one to clear. WRITE_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 5 transfers later)
//
// ClearWriteerror clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCh7ctrltrigType) ClearWriteerror() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)|RegisterCh7ctrltrigFieldWriteerrorMask)
}

const (
	RegisterCh7ctrltrigFieldReaderrorShift = 30
	RegisterCh7ctrltrigFieldReaderrorMask  = 0x40000000
)

// GetReaderror If 1, the channel received a read bus error. Write one to clear. READ_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 3 transfers later)
func (r *RegisterCh7ctrltrigType) GetReaderror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh7ctrltrigFieldReaderrorMask) != 0
}

// ClearReaderror If 1, the channel received a read bus error. Write one to clear. READ_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 3 transfers later)
//
// ClearReaderror clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCh7ctrltrigType) ClearReaderror() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)|RegisterCh7ctrltrigFieldReaderrorMask)
}

const (
	RegisterCh7ctrltrigFieldAhberrorShift = 31
	RegisterCh7ctrltrigFieldAhberrorMask  = 0x80000000
)

// GetAhberror Logical OR of the READ_ERROR and WRITE_ERROR flags. The channel halts when it encounters any bus error, and always raises its channel IRQ flag.
func (r *RegisterCh7ctrltrigType) GetAhberror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh7ctrltrigFieldAhberrorMask) != 0
}

// RegisterCh7al1ctrlType Alias for channel 7 CTRL register
type RegisterCh7al1ctrlType uint32

func (r *RegisterCh7al1ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh7al1ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh7al1ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh7al1ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh7al1ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh7al1ctrlFieldCh7al1ctrlShift = 0
	RegisterCh7al1ctrlFieldCh7al1ctrlMask  = 0xffffffff
)

func (r *RegisterCh7al1ctrlType) GetCh7al1ctrl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh7al1ctrlFieldCh7al1ctrlMask) >> RegisterCh7al1ctrlFieldCh7al1ctrlShift)
}

func (r *RegisterCh7al1ctrlType) SetCh7al1ctrl(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh7al1ctrlFieldCh7al1ctrlMask)|(uint32(value)<<RegisterCh7al1ctrlFieldCh7al1ctrlShift))
}

// RegisterCh7al1readaddrType Alias for channel 7 READ_ADDR register
type RegisterCh7al1readaddrType uint32

func (r *RegisterCh7al1readaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh7al1readaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh7al1readaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh7al1readaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh7al1readaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh7al1readaddrFieldCh7al1readaddrShift = 0
	RegisterCh7al1readaddrFieldCh7al1readaddrMask  = 0xffffffff
)

func (r *RegisterCh7al1readaddrType) GetCh7al1readaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh7al1readaddrFieldCh7al1readaddrMask) >> RegisterCh7al1readaddrFieldCh7al1readaddrShift)
}

func (r *RegisterCh7al1readaddrType) SetCh7al1readaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh7al1readaddrFieldCh7al1readaddrMask)|(uint32(value)<<RegisterCh7al1readaddrFieldCh7al1readaddrShift))
}

// RegisterCh7al1writeaddrType Alias for channel 7 WRITE_ADDR register
type RegisterCh7al1writeaddrType uint32

func (r *RegisterCh7al1writeaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh7al1writeaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh7al1writeaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh7al1writeaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh7al1writeaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh7al1writeaddrFieldCh7al1writeaddrShift = 0
	RegisterCh7al1writeaddrFieldCh7al1writeaddrMask  = 0xffffffff
)

func (r *RegisterCh7al1writeaddrType) GetCh7al1writeaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh7al1writeaddrFieldCh7al1writeaddrMask) >> RegisterCh7al1writeaddrFieldCh7al1writeaddrShift)
}

func (r *RegisterCh7al1writeaddrType) SetCh7al1writeaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh7al1writeaddrFieldCh7al1writeaddrMask)|(uint32(value)<<RegisterCh7al1writeaddrFieldCh7al1writeaddrShift))
}

// RegisterCh7al1transcounttrigType Alias for channel 7 TRANS_COUNT register This is a trigger register (0xc). Writing a nonzero value will reload the channel counter and start the channel.
type RegisterCh7al1transcounttrigType uint32

func (r *RegisterCh7al1transcounttrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh7al1transcounttrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh7al1transcounttrigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh7al1transcounttrigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh7al1transcounttrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh7al1transcounttrigFieldCh7al1transcounttrigShift = 0
	RegisterCh7al1transcounttrigFieldCh7al1transcounttrigMask  = 0xffffffff
)

func (r *RegisterCh7al1transcounttrigType) GetCh7al1transcounttrig() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh7al1transcounttrigFieldCh7al1transcounttrigMask) >> RegisterCh7al1transcounttrigFieldCh7al1transcounttrigShift)
}

func (r *RegisterCh7al1transcounttrigType) SetCh7al1transcounttrig(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh7al1transcounttrigFieldCh7al1transcounttrigMask)|(uint32(value)<<RegisterCh7al1transcounttrigFieldCh7al1transcounttrigShift))
}

// RegisterCh7al2ctrlType Alias for channel 7 CTRL register
type RegisterCh7al2ctrlType uint32

func (r *RegisterCh7al2ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh7al2ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh7al2ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh7al2ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh7al2ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh7al2ctrlFieldCh7al2ctrlShift = 0
	RegisterCh7al2ctrlFieldCh7al2ctrlMask  = 0xffffffff
)

func (r *RegisterCh7al2ctrlType) GetCh7al2ctrl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh7al2ctrlFieldCh7al2ctrlMask) >> RegisterCh7al2ctrlFieldCh7al2ctrlShift)
}

func (r *RegisterCh7al2ctrlType) SetCh7al2ctrl(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh7al2ctrlFieldCh7al2ctrlMask)|(uint32(value)<<RegisterCh7al2ctrlFieldCh7al2ctrlShift))
}

// RegisterCh7al2transcountType Alias for channel 7 TRANS_COUNT register
type RegisterCh7al2transcountType uint32

func (r *RegisterCh7al2transcountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh7al2transcountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh7al2transcountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh7al2transcountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh7al2transcountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh7al2transcountFieldCh7al2transcountShift = 0
	RegisterCh7al2transcountFieldCh7al2transcountMask  = 0xffffffff
)

func (r *RegisterCh7al2transcountType) GetCh7al2transcount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh7al2transcountFieldCh7al2transcountMask) >> RegisterCh7al2transcountFieldCh7al2transcountShift)
}

func (r *RegisterCh7al2transcountType) SetCh7al2transcount(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh7al2transcountFieldCh7al2transcountMask)|(uint32(value)<<RegisterCh7al2transcountFieldCh7al2transcountShift))
}

// RegisterCh7al2readaddrType Alias for channel 7 READ_ADDR register
type RegisterCh7al2readaddrType uint32

func (r *RegisterCh7al2readaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh7al2readaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh7al2readaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh7al2readaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh7al2readaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh7al2readaddrFieldCh7al2readaddrShift = 0
	RegisterCh7al2readaddrFieldCh7al2readaddrMask  = 0xffffffff
)

func (r *RegisterCh7al2readaddrType) GetCh7al2readaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh7al2readaddrFieldCh7al2readaddrMask) >> RegisterCh7al2readaddrFieldCh7al2readaddrShift)
}

func (r *RegisterCh7al2readaddrType) SetCh7al2readaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh7al2readaddrFieldCh7al2readaddrMask)|(uint32(value)<<RegisterCh7al2readaddrFieldCh7al2readaddrShift))
}

// RegisterCh7al2writeaddrtrigType Alias for channel 7 WRITE_ADDR register This is a trigger register (0xc). Writing a nonzero value will reload the channel counter and start the channel.
type RegisterCh7al2writeaddrtrigType uint32

func (r *RegisterCh7al2writeaddrtrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh7al2writeaddrtrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh7al2writeaddrtrigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh7al2writeaddrtrigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh7al2writeaddrtrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh7al2writeaddrtrigFieldCh7al2writeaddrtrigShift = 0
	RegisterCh7al2writeaddrtrigFieldCh7al2writeaddrtrigMask  = 0xffffffff
)

func (r *RegisterCh7al2writeaddrtrigType) GetCh7al2writeaddrtrig() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh7al2writeaddrtrigFieldCh7al2writeaddrtrigMask) >> RegisterCh7al2writeaddrtrigFieldCh7al2writeaddrtrigShift)
}

func (r *RegisterCh7al2writeaddrtrigType) SetCh7al2writeaddrtrig(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh7al2writeaddrtrigFieldCh7al2writeaddrtrigMask)|(uint32(value)<<RegisterCh7al2writeaddrtrigFieldCh7al2writeaddrtrigShift))
}

// RegisterCh7al3ctrlType Alias for channel 7 CTRL register
type RegisterCh7al3ctrlType uint32

func (r *RegisterCh7al3ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh7al3ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh7al3ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh7al3ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh7al3ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh7al3ctrlFieldCh7al3ctrlShift = 0
	RegisterCh7al3ctrlFieldCh7al3ctrlMask  = 0xffffffff
)

func (r *RegisterCh7al3ctrlType) GetCh7al3ctrl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh7al3ctrlFieldCh7al3ctrlMask) >> RegisterCh7al3ctrlFieldCh7al3ctrlShift)
}

func (r *RegisterCh7al3ctrlType) SetCh7al3ctrl(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh7al3ctrlFieldCh7al3ctrlMask)|(uint32(value)<<RegisterCh7al3ctrlFieldCh7al3ctrlShift))
}

// RegisterCh7al3writeaddrType Alias for channel 7 WRITE_ADDR register
type RegisterCh7al3writeaddrType uint32

func (r *RegisterCh7al3writeaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh7al3writeaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh7al3writeaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh7al3writeaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh7al3writeaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh7al3writeaddrFieldCh7al3writeaddrShift = 0
	RegisterCh7al3writeaddrFieldCh7al3writeaddrMask  = 0xffffffff
)

func (r *RegisterCh7al3writeaddrType) GetCh7al3writeaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh7al3writeaddrFieldCh7al3writeaddrMask) >> RegisterCh7al3writeaddrFieldCh7al3writeaddrShift)
}

func (r *RegisterCh7al3writeaddrType) SetCh7al3writeaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh7al3writeaddrFieldCh7al3writeaddrMask)|(uint32(value)<<RegisterCh7al3writeaddrFieldCh7al3writeaddrShift))
}

// RegisterCh7al3transcountType Alias for channel 7 TRANS_COUNT register
type RegisterCh7al3transcountType uint32

func (r *RegisterCh7al3transcountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh7al3transcountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh7al3transcountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh7al3transcountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh7al3transcountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh7al3transcountFieldCh7al3transcountShift = 0
	RegisterCh7al3transcountFieldCh7al3transcountMask  = 0xffffffff
)

func (r *RegisterCh7al3transcountType) GetCh7al3transcount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh7al3transcountFieldCh7al3transcountMask) >> RegisterCh7al3transcountFieldCh7al3transcountShift)
}

func (r *RegisterCh7al3transcountType) SetCh7al3transcount(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh7al3transcountFieldCh7al3transcountMask)|(uint32(value)<<RegisterCh7al3transcountFieldCh7al3transcountShift))
}

// RegisterCh7al3readaddrtrigType Alias for channel 7 READ_ADDR register This is a trigger register (0xc). Writing a nonzero value will reload the channel counter and start the channel.
type RegisterCh7al3readaddrtrigType uint32

func (r *RegisterCh7al3readaddrtrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh7al3readaddrtrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh7al3readaddrtrigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh7al3readaddrtrigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh7al3readaddrtrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh7al3readaddrtrigFieldCh7al3readaddrtrigShift = 0
	RegisterCh7al3readaddrtrigFieldCh7al3readaddrtrigMask  = 0xffffffff
)

func (r *RegisterCh7al3readaddrtrigType) GetCh7al3readaddrtrig() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh7al3readaddrtrigFieldCh7al3readaddrtrigMask) >> RegisterCh7al3readaddrtrigFieldCh7al3readaddrtrigShift)
}

func (r *RegisterCh7al3readaddrtrigType) SetCh7al3readaddrtrig(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh7al3readaddrtrigFieldCh7al3readaddrtrigMask)|(uint32(value)<<RegisterCh7al3readaddrtrigFieldCh7al3readaddrtrigShift))
}

// RegisterCh8readaddrType DMA Channel 8 Read Address pointer
type RegisterCh8readaddrType uint32

func (r *RegisterCh8readaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh8readaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh8readaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh8readaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh8readaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh8readaddrFieldCh8readaddrShift = 0
	RegisterCh8readaddrFieldCh8readaddrMask  = 0xffffffff
)

// GetCh8readaddr This register updates automatically each time a read completes. The current value is the next address to be read by this channel.
func (r *RegisterCh8readaddrType) GetCh8readaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh8readaddrFieldCh8readaddrMask) >> RegisterCh8readaddrFieldCh8readaddrShift)
}

// SetCh8readaddr This register updates automatically each time a read completes. The current value is the next address to be read by this channel.
func (r *RegisterCh8readaddrType) SetCh8readaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh8readaddrFieldCh8readaddrMask)|(uint32(value)<<RegisterCh8readaddrFieldCh8readaddrShift))
}

// RegisterCh8writeaddrType DMA Channel 8 Write Address pointer
type RegisterCh8writeaddrType uint32

func (r *RegisterCh8writeaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh8writeaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh8writeaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh8writeaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh8writeaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh8writeaddrFieldCh8writeaddrShift = 0
	RegisterCh8writeaddrFieldCh8writeaddrMask  = 0xffffffff
)

// GetCh8writeaddr This register updates automatically each time a write completes. The current value is the next address to be written by this channel.
func (r *RegisterCh8writeaddrType) GetCh8writeaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh8writeaddrFieldCh8writeaddrMask) >> RegisterCh8writeaddrFieldCh8writeaddrShift)
}

// SetCh8writeaddr This register updates automatically each time a write completes. The current value is the next address to be written by this channel.
func (r *RegisterCh8writeaddrType) SetCh8writeaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh8writeaddrFieldCh8writeaddrMask)|(uint32(value)<<RegisterCh8writeaddrFieldCh8writeaddrShift))
}

// RegisterCh8transcountType DMA Channel 8 Transfer Count
type RegisterCh8transcountType uint32

func (r *RegisterCh8transcountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh8transcountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh8transcountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh8transcountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh8transcountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh8transcountFieldCh8transcountShift = 0
	RegisterCh8transcountFieldCh8transcountMask  = 0xffffffff
)

// GetCh8transcount Program the number of bus transfers a channel will perform before halting. Note that, if transfers are larger than one byte in size, this is not equal to the number of bytes transferred (see CTRL_DATA_SIZE). When the channel is active, reading this register shows the number of transfers remaining, updating automatically each time a write transfer completes. Writing this register sets the RELOAD value for the transfer counter. Each time this channel is triggered, the RELOAD value is copied into the live transfer counter. The channel can be started multiple times, and will perform the same number of transfers each time, as programmed by most recent write. The RELOAD value can be observed at CHx_DBG_TCR. If TRANS_COUNT is used as a trigger, the written value is used immediately as the length of the new transfer sequence, as well as being written to RELOAD.
func (r *RegisterCh8transcountType) GetCh8transcount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh8transcountFieldCh8transcountMask) >> RegisterCh8transcountFieldCh8transcountShift)
}

// SetCh8transcount Program the number of bus transfers a channel will perform before halting. Note that, if transfers are larger than one byte in size, this is not equal to the number of bytes transferred (see CTRL_DATA_SIZE). When the channel is active, reading this register shows the number of transfers remaining, updating automatically each time a write transfer completes. Writing this register sets the RELOAD value for the transfer counter. Each time this channel is triggered, the RELOAD value is copied into the live transfer counter. The channel can be started multiple times, and will perform the same number of transfers each time, as programmed by most recent write. The RELOAD value can be observed at CHx_DBG_TCR. If TRANS_COUNT is used as a trigger, the written value is used immediately as the length of the new transfer sequence, as well as being written to RELOAD.
func (r *RegisterCh8transcountType) SetCh8transcount(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh8transcountFieldCh8transcountMask)|(uint32(value)<<RegisterCh8transcountFieldCh8transcountShift))
}

// RegisterCh8ctrltrigType DMA Channel 8 Control and Status
type RegisterCh8ctrltrigType uint32

func (r *RegisterCh8ctrltrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh8ctrltrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCh8ctrltrigType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCh8ctrltrigType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)&^mask)
}

func (r *RegisterCh8ctrltrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh8ctrltrigFieldEnShift = 0
	RegisterCh8ctrltrigFieldEnMask  = 0x1
)

// GetEn DMA Channel Enable. When 1, the channel will respond to triggering events, which will cause it to become BUSY and start transferring data. When 0, the channel will ignore triggers, stop issuing transfers, and pause the current transfer sequence (i.e. BUSY will remain high if already high)
func (r *RegisterCh8ctrltrigType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh8ctrltrigFieldEnMask) != 0
}

// SetEn DMA Channel Enable. When 1, the channel will respond to triggering events, which will cause it to become BUSY and start transferring data. When 0, the channel will ignore triggers, stop issuing transfers, and pause the current transfer sequence (i.e. BUSY will remain high if already high)
func (r *RegisterCh8ctrltrigType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffe)|RegisterCh8ctrltrigFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffe)&^RegisterCh8ctrltrigFieldEnMask)
	}
}

const (
	RegisterCh8ctrltrigFieldHighpriorityShift = 1
	RegisterCh8ctrltrigFieldHighpriorityMask  = 0x2
)

// GetHighpriority HIGH_PRIORITY gives a channel preferential treatment in issue scheduling: in each scheduling round, all high priority channels are considered first, and then only a single low priority channel, before returning to the high priority channels. This only affects the order in which the DMA schedules channels. The DMA's bus priority is not changed. If the DMA is not saturated then a low priority channel will see no loss of throughput.
func (r *RegisterCh8ctrltrigType) GetHighpriority() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh8ctrltrigFieldHighpriorityMask) != 0
}

// SetHighpriority HIGH_PRIORITY gives a channel preferential treatment in issue scheduling: in each scheduling round, all high priority channels are considered first, and then only a single low priority channel, before returning to the high priority channels. This only affects the order in which the DMA schedules channels. The DMA's bus priority is not changed. If the DMA is not saturated then a low priority channel will see no loss of throughput.
func (r *RegisterCh8ctrltrigType) SetHighpriority(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffd)|RegisterCh8ctrltrigFieldHighpriorityMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffd)&^RegisterCh8ctrltrigFieldHighpriorityMask)
	}
}

type RegisterCh8ctrltrigFieldData_sizeEnumType uint8

const (
	RegisterCh8ctrltrigFieldDatasizeEnumSize_byte     RegisterCh8ctrltrigFieldData_sizeEnumType = 0x0
	RegisterCh8ctrltrigFieldDatasizeEnumSize_halfword RegisterCh8ctrltrigFieldData_sizeEnumType = 0x1
	RegisterCh8ctrltrigFieldDatasizeEnumSize_word     RegisterCh8ctrltrigFieldData_sizeEnumType = 0x2

	RegisterCh8ctrltrigFieldDatasizeShift = 2
	RegisterCh8ctrltrigFieldDatasizeMask  = 0xc
)

// GetDatasize Set the size of each bus transfer (byte/halfword/word). READ_ADDR and WRITE_ADDR advance by this amount (1/2/4 bytes) with each transfer.
func (r *RegisterCh8ctrltrigType) GetDatasize() RegisterCh8ctrltrigFieldData_sizeEnumType {
	return RegisterCh8ctrltrigFieldData_sizeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh8ctrltrigFieldDatasizeMask) >> RegisterCh8ctrltrigFieldDatasizeShift)
}

// SetDatasize Set the size of each bus transfer (byte/halfword/word). READ_ADDR and WRITE_ADDR advance by this amount (1/2/4 bytes) with each transfer.
func (r *RegisterCh8ctrltrigType) SetDatasize(value RegisterCh8ctrltrigFieldData_sizeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffff3)|(uint32(value)<<RegisterCh8ctrltrigFieldDatasizeShift))
}

const (
	RegisterCh8ctrltrigFieldIncrreadShift = 4
	RegisterCh8ctrltrigFieldIncrreadMask  = 0x10
)

// GetIncrread If 1, the read address increments with each transfer. If 0, each read is directed to the same, initial address. Generally this should be disabled for peripheral-to-memory transfers.
func (r *RegisterCh8ctrltrigType) GetIncrread() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh8ctrltrigFieldIncrreadMask) != 0
}

// SetIncrread If 1, the read address increments with each transfer. If 0, each read is directed to the same, initial address. Generally this should be disabled for peripheral-to-memory transfers.
func (r *RegisterCh8ctrltrigType) SetIncrread(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffef)|RegisterCh8ctrltrigFieldIncrreadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffef)&^RegisterCh8ctrltrigFieldIncrreadMask)
	}
}

const (
	RegisterCh8ctrltrigFieldIncrwriteShift = 5
	RegisterCh8ctrltrigFieldIncrwriteMask  = 0x20
)

// GetIncrwrite If 1, the write address increments with each transfer. If 0, each write is directed to the same, initial address. Generally this should be disabled for memory-to-peripheral transfers.
func (r *RegisterCh8ctrltrigType) GetIncrwrite() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh8ctrltrigFieldIncrwriteMask) != 0
}

// SetIncrwrite If 1, the write address increments with each transfer. If 0, each write is directed to the same, initial address. Generally this should be disabled for memory-to-peripheral transfers.
func (r *RegisterCh8ctrltrigType) SetIncrwrite(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffdf)|RegisterCh8ctrltrigFieldIncrwriteMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffdf)&^RegisterCh8ctrltrigFieldIncrwriteMask)
	}
}

type RegisterCh8ctrltrigFieldRing_sizeEnumType uint8

const (
	RegisterCh8ctrltrigFieldRingsizeEnumRing_none RegisterCh8ctrltrigFieldRing_sizeEnumType = 0x0

	RegisterCh8ctrltrigFieldRingsizeShift = 6
	RegisterCh8ctrltrigFieldRingsizeMask  = 0x3c0
)

// GetRingsize Size of address wrap region. If 0, don't wrap. For values n > 0, only the lower n bits of the address will change. This wraps the address on a (1 << n) byte boundary, facilitating access to naturally-aligned ring buffers. Ring sizes between 2 and 32768 bytes are possible. This can apply to either read or write addresses, based on value of RING_SEL.
func (r *RegisterCh8ctrltrigType) GetRingsize() RegisterCh8ctrltrigFieldRing_sizeEnumType {
	return RegisterCh8ctrltrigFieldRing_sizeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh8ctrltrigFieldRingsizeMask) >> RegisterCh8ctrltrigFieldRingsizeShift)
}

// SetRingsize Size of address wrap region. If 0, don't wrap. For values n > 0, only the lower n bits of the address will change. This wraps the address on a (1 << n) byte boundary, facilitating access to naturally-aligned ring buffers. Ring sizes between 2 and 32768 bytes are possible. This can apply to either read or write addresses, based on value of RING_SEL.
func (r *RegisterCh8ctrltrigType) SetRingsize(value RegisterCh8ctrltrigFieldRing_sizeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffc3f)|(uint32(value)<<RegisterCh8ctrltrigFieldRingsizeShift))
}

const (
	RegisterCh8ctrltrigFieldRingselShift = 10
	RegisterCh8ctrltrigFieldRingselMask  = 0x400
)

// GetRingsel Select whether RING_SIZE applies to read or write addresses. If 0, read addresses are wrapped on a (1 << RING_SIZE) boundary. If 1, write addresses are wrapped.
func (r *RegisterCh8ctrltrigType) GetRingsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh8ctrltrigFieldRingselMask) != 0
}

// SetRingsel Select whether RING_SIZE applies to read or write addresses. If 0, read addresses are wrapped on a (1 << RING_SIZE) boundary. If 1, write addresses are wrapped.
func (r *RegisterCh8ctrltrigType) SetRingsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffbff)|RegisterCh8ctrltrigFieldRingselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffbff)&^RegisterCh8ctrltrigFieldRingselMask)
	}
}

const (
	RegisterCh8ctrltrigFieldChaintoShift = 11
	RegisterCh8ctrltrigFieldChaintoMask  = 0x7800
)

// GetChainto When this channel completes, it will trigger the channel indicated by CHAIN_TO. Disable by setting CHAIN_TO = _(this channel)_.
func (r *RegisterCh8ctrltrigType) GetChainto() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh8ctrltrigFieldChaintoMask) >> RegisterCh8ctrltrigFieldChaintoShift)
}

// SetChainto When this channel completes, it will trigger the channel indicated by CHAIN_TO. Disable by setting CHAIN_TO = _(this channel)_.
func (r *RegisterCh8ctrltrigType) SetChainto(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xff87ff)|(uint32(value)<<RegisterCh8ctrltrigFieldChaintoShift))
}

type RegisterCh8ctrltrigFieldTreq_selEnumType uint8

const (
	// RegisterCh8ctrltrigFieldTreqselEnumPio0_tx0 Select PIO0's TX FIFO 0 as TREQ
	RegisterCh8ctrltrigFieldTreqselEnumPio0_tx0 RegisterCh8ctrltrigFieldTreq_selEnumType = 0x0

	// RegisterCh8ctrltrigFieldTreqselEnumPio0_tx1 Select PIO0's TX FIFO 1 as TREQ
	RegisterCh8ctrltrigFieldTreqselEnumPio0_tx1 RegisterCh8ctrltrigFieldTreq_selEnumType = 0x1

	// RegisterCh8ctrltrigFieldTreqselEnumPio0_tx2 Select PIO0's TX FIFO 2 as TREQ
	RegisterCh8ctrltrigFieldTreqselEnumPio0_tx2 RegisterCh8ctrltrigFieldTreq_selEnumType = 0x2

	// RegisterCh8ctrltrigFieldTreqselEnumPio0_tx3 Select PIO0's TX FIFO 3 as TREQ
	RegisterCh8ctrltrigFieldTreqselEnumPio0_tx3 RegisterCh8ctrltrigFieldTreq_selEnumType = 0x3

	// RegisterCh8ctrltrigFieldTreqselEnumPio0_rx0 Select PIO0's RX FIFO 0 as TREQ
	RegisterCh8ctrltrigFieldTreqselEnumPio0_rx0 RegisterCh8ctrltrigFieldTreq_selEnumType = 0x4

	// RegisterCh8ctrltrigFieldTreqselEnumPio0_rx1 Select PIO0's RX FIFO 1 as TREQ
	RegisterCh8ctrltrigFieldTreqselEnumPio0_rx1 RegisterCh8ctrltrigFieldTreq_selEnumType = 0x5

	// RegisterCh8ctrltrigFieldTreqselEnumPio0_rx2 Select PIO0's RX FIFO 2 as TREQ
	RegisterCh8ctrltrigFieldTreqselEnumPio0_rx2 RegisterCh8ctrltrigFieldTreq_selEnumType = 0x6

	// RegisterCh8ctrltrigFieldTreqselEnumPio0_rx3 Select PIO0's RX FIFO 3 as TREQ
	RegisterCh8ctrltrigFieldTreqselEnumPio0_rx3 RegisterCh8ctrltrigFieldTreq_selEnumType = 0x7

	// RegisterCh8ctrltrigFieldTreqselEnumPio1_tx0 Select PIO1's TX FIFO 0 as TREQ
	RegisterCh8ctrltrigFieldTreqselEnumPio1_tx0 RegisterCh8ctrltrigFieldTreq_selEnumType = 0x8

	// RegisterCh8ctrltrigFieldTreqselEnumPio1_tx1 Select PIO1's TX FIFO 1 as TREQ
	RegisterCh8ctrltrigFieldTreqselEnumPio1_tx1 RegisterCh8ctrltrigFieldTreq_selEnumType = 0x9

	// RegisterCh8ctrltrigFieldTreqselEnumPio1_tx2 Select PIO1's TX FIFO 2 as TREQ
	RegisterCh8ctrltrigFieldTreqselEnumPio1_tx2 RegisterCh8ctrltrigFieldTreq_selEnumType = 0xa

	// RegisterCh8ctrltrigFieldTreqselEnumPio1_tx3 Select PIO1's TX FIFO 3 as TREQ
	RegisterCh8ctrltrigFieldTreqselEnumPio1_tx3 RegisterCh8ctrltrigFieldTreq_selEnumType = 0xb

	// RegisterCh8ctrltrigFieldTreqselEnumPio1_rx0 Select PIO1's RX FIFO 0 as TREQ
	RegisterCh8ctrltrigFieldTreqselEnumPio1_rx0 RegisterCh8ctrltrigFieldTreq_selEnumType = 0xc

	// RegisterCh8ctrltrigFieldTreqselEnumPio1_rx1 Select PIO1's RX FIFO 1 as TREQ
	RegisterCh8ctrltrigFieldTreqselEnumPio1_rx1 RegisterCh8ctrltrigFieldTreq_selEnumType = 0xd

	// RegisterCh8ctrltrigFieldTreqselEnumPio1_rx2 Select PIO1's RX FIFO 2 as TREQ
	RegisterCh8ctrltrigFieldTreqselEnumPio1_rx2 RegisterCh8ctrltrigFieldTreq_selEnumType = 0xe

	// RegisterCh8ctrltrigFieldTreqselEnumPio1_rx3 Select PIO1's RX FIFO 3 as TREQ
	RegisterCh8ctrltrigFieldTreqselEnumPio1_rx3 RegisterCh8ctrltrigFieldTreq_selEnumType = 0xf

	// RegisterCh8ctrltrigFieldTreqselEnumSpi0_tx Select SPI0's TX FIFO as TREQ
	RegisterCh8ctrltrigFieldTreqselEnumSpi0_tx RegisterCh8ctrltrigFieldTreq_selEnumType = 0x10

	// RegisterCh8ctrltrigFieldTreqselEnumSpi0_rx Select SPI0's RX FIFO as TREQ
	RegisterCh8ctrltrigFieldTreqselEnumSpi0_rx RegisterCh8ctrltrigFieldTreq_selEnumType = 0x11

	// RegisterCh8ctrltrigFieldTreqselEnumSpi1_tx Select SPI1's TX FIFO as TREQ
	RegisterCh8ctrltrigFieldTreqselEnumSpi1_tx RegisterCh8ctrltrigFieldTreq_selEnumType = 0x12

	// RegisterCh8ctrltrigFieldTreqselEnumSpi1_rx Select SPI1's RX FIFO as TREQ
	RegisterCh8ctrltrigFieldTreqselEnumSpi1_rx RegisterCh8ctrltrigFieldTreq_selEnumType = 0x13

	// RegisterCh8ctrltrigFieldTreqselEnumUart0_tx Select UART0's TX FIFO as TREQ
	RegisterCh8ctrltrigFieldTreqselEnumUart0_tx RegisterCh8ctrltrigFieldTreq_selEnumType = 0x14

	// RegisterCh8ctrltrigFieldTreqselEnumUart0_rx Select UART0's RX FIFO as TREQ
	RegisterCh8ctrltrigFieldTreqselEnumUart0_rx RegisterCh8ctrltrigFieldTreq_selEnumType = 0x15

	// RegisterCh8ctrltrigFieldTreqselEnumUart1_tx Select UART1's TX FIFO as TREQ
	RegisterCh8ctrltrigFieldTreqselEnumUart1_tx RegisterCh8ctrltrigFieldTreq_selEnumType = 0x16

	// RegisterCh8ctrltrigFieldTreqselEnumUart1_rx Select UART1's RX FIFO as TREQ
	RegisterCh8ctrltrigFieldTreqselEnumUart1_rx RegisterCh8ctrltrigFieldTreq_selEnumType = 0x17

	// RegisterCh8ctrltrigFieldTreqselEnumPwm_wrap0 Select PWM Counter 0's Wrap Value as TREQ
	RegisterCh8ctrltrigFieldTreqselEnumPwm_wrap0 RegisterCh8ctrltrigFieldTreq_selEnumType = 0x18

	// RegisterCh8ctrltrigFieldTreqselEnumPwm_wrap1 Select PWM Counter 1's Wrap Value as TREQ
	RegisterCh8ctrltrigFieldTreqselEnumPwm_wrap1 RegisterCh8ctrltrigFieldTreq_selEnumType = 0x19

	// RegisterCh8ctrltrigFieldTreqselEnumPwm_wrap2 Select PWM Counter 2's Wrap Value as TREQ
	RegisterCh8ctrltrigFieldTreqselEnumPwm_wrap2 RegisterCh8ctrltrigFieldTreq_selEnumType = 0x1a

	// RegisterCh8ctrltrigFieldTreqselEnumPwm_wrap3 Select PWM Counter 3's Wrap Value as TREQ
	RegisterCh8ctrltrigFieldTreqselEnumPwm_wrap3 RegisterCh8ctrltrigFieldTreq_selEnumType = 0x1b

	// RegisterCh8ctrltrigFieldTreqselEnumPwm_wrap4 Select PWM Counter 4's Wrap Value as TREQ
	RegisterCh8ctrltrigFieldTreqselEnumPwm_wrap4 RegisterCh8ctrltrigFieldTreq_selEnumType = 0x1c

	// RegisterCh8ctrltrigFieldTreqselEnumPwm_wrap5 Select PWM Counter 5's Wrap Value as TREQ
	RegisterCh8ctrltrigFieldTreqselEnumPwm_wrap5 RegisterCh8ctrltrigFieldTreq_selEnumType = 0x1d

	// RegisterCh8ctrltrigFieldTreqselEnumPwm_wrap6 Select PWM Counter 6's Wrap Value as TREQ
	RegisterCh8ctrltrigFieldTreqselEnumPwm_wrap6 RegisterCh8ctrltrigFieldTreq_selEnumType = 0x1e

	// RegisterCh8ctrltrigFieldTreqselEnumPwm_wrap7 Select PWM Counter 7's Wrap Value as TREQ
	RegisterCh8ctrltrigFieldTreqselEnumPwm_wrap7 RegisterCh8ctrltrigFieldTreq_selEnumType = 0x1f

	// RegisterCh8ctrltrigFieldTreqselEnumI2c0_tx Select I2C0's TX FIFO as TREQ
	RegisterCh8ctrltrigFieldTreqselEnumI2c0_tx RegisterCh8ctrltrigFieldTreq_selEnumType = 0x20

	// RegisterCh8ctrltrigFieldTreqselEnumI2c0_rx Select I2C0's RX FIFO as TREQ
	RegisterCh8ctrltrigFieldTreqselEnumI2c0_rx RegisterCh8ctrltrigFieldTreq_selEnumType = 0x21

	// RegisterCh8ctrltrigFieldTreqselEnumI2c1_tx Select I2C1's TX FIFO as TREQ
	RegisterCh8ctrltrigFieldTreqselEnumI2c1_tx RegisterCh8ctrltrigFieldTreq_selEnumType = 0x22

	// RegisterCh8ctrltrigFieldTreqselEnumI2c1_rx Select I2C1's RX FIFO as TREQ
	RegisterCh8ctrltrigFieldTreqselEnumI2c1_rx RegisterCh8ctrltrigFieldTreq_selEnumType = 0x23

	// RegisterCh8ctrltrigFieldTreqselEnumAdc Select the ADC as TREQ
	RegisterCh8ctrltrigFieldTreqselEnumAdc RegisterCh8ctrltrigFieldTreq_selEnumType = 0x24

	// RegisterCh8ctrltrigFieldTreqselEnumXip_stream Select the XIP Streaming FIFO as TREQ
	RegisterCh8ctrltrigFieldTreqselEnumXip_stream RegisterCh8ctrltrigFieldTreq_selEnumType = 0x25

	// RegisterCh8ctrltrigFieldTreqselEnumXip_ssitx Select the XIP SSI TX FIFO as TREQ
	RegisterCh8ctrltrigFieldTreqselEnumXip_ssitx RegisterCh8ctrltrigFieldTreq_selEnumType = 0x26

	// RegisterCh8ctrltrigFieldTreqselEnumXip_ssirx Select the XIP SSI RX FIFO as TREQ
	RegisterCh8ctrltrigFieldTreqselEnumXip_ssirx RegisterCh8ctrltrigFieldTreq_selEnumType = 0x27

	// RegisterCh8ctrltrigFieldTreqselEnumTimer0 Select Timer 0 as TREQ
	RegisterCh8ctrltrigFieldTreqselEnumTimer0 RegisterCh8ctrltrigFieldTreq_selEnumType = 0x3b

	// RegisterCh8ctrltrigFieldTreqselEnumTimer1 Select Timer 1 as TREQ
	RegisterCh8ctrltrigFieldTreqselEnumTimer1 RegisterCh8ctrltrigFieldTreq_selEnumType = 0x3c

	// RegisterCh8ctrltrigFieldTreqselEnumTimer2 Select Timer 2 as TREQ (Optional)
	RegisterCh8ctrltrigFieldTreqselEnumTimer2 RegisterCh8ctrltrigFieldTreq_selEnumType = 0x3d

	// RegisterCh8ctrltrigFieldTreqselEnumTimer3 Select Timer 3 as TREQ (Optional)
	RegisterCh8ctrltrigFieldTreqselEnumTimer3 RegisterCh8ctrltrigFieldTreq_selEnumType = 0x3e

	// RegisterCh8ctrltrigFieldTreqselEnumPermanent Permanent request, for unpaced transfers.
	RegisterCh8ctrltrigFieldTreqselEnumPermanent RegisterCh8ctrltrigFieldTreq_selEnumType = 0x3f

	RegisterCh8ctrltrigFieldTreqselShift = 15
	RegisterCh8ctrltrigFieldTreqselMask  = 0x1f8000
)

// GetTreqsel Select a Transfer Request signal. The channel uses the transfer request signal to pace its data transfer rate. Sources for TREQ signals are internal (TIMERS) or external (DREQ, a Data Request from the system). 0x0 to 0x3a -> select DREQ n as TREQ
func (r *RegisterCh8ctrltrigType) GetTreqsel() RegisterCh8ctrltrigFieldTreq_selEnumType {
	return RegisterCh8ctrltrigFieldTreq_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh8ctrltrigFieldTreqselMask) >> RegisterCh8ctrltrigFieldTreqselShift)
}

// SetTreqsel Select a Transfer Request signal. The channel uses the transfer request signal to pace its data transfer rate. Sources for TREQ signals are internal (TIMERS) or external (DREQ, a Data Request from the system). 0x0 to 0x3a -> select DREQ n as TREQ
func (r *RegisterCh8ctrltrigType) SetTreqsel(value RegisterCh8ctrltrigFieldTreq_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xe07fff)|(uint32(value)<<RegisterCh8ctrltrigFieldTreqselShift))
}

const (
	RegisterCh8ctrltrigFieldIrqquietShift = 21
	RegisterCh8ctrltrigFieldIrqquietMask  = 0x200000
)

// GetIrqquiet In QUIET mode, the channel does not generate IRQs at the end of every transfer block. Instead, an IRQ is raised when NULL is written to a trigger register, indicating the end of a control block chain. This reduces the number of interrupts to be serviced by the CPU when transferring a DMA chain of many small control blocks.
func (r *RegisterCh8ctrltrigType) GetIrqquiet() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh8ctrltrigFieldIrqquietMask) != 0
}

// SetIrqquiet In QUIET mode, the channel does not generate IRQs at the end of every transfer block. Instead, an IRQ is raised when NULL is written to a trigger register, indicating the end of a control block chain. This reduces the number of interrupts to be serviced by the CPU when transferring a DMA chain of many small control blocks.
func (r *RegisterCh8ctrltrigType) SetIrqquiet(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdfffff)|RegisterCh8ctrltrigFieldIrqquietMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdfffff)&^RegisterCh8ctrltrigFieldIrqquietMask)
	}
}

const (
	RegisterCh8ctrltrigFieldBswapShift = 22
	RegisterCh8ctrltrigFieldBswapMask  = 0x400000
)

// GetBswap Apply byte-swap transformation to DMA data. For byte data, this has no effect. For halfword data, the two bytes of each halfword are swapped. For word data, the four bytes of each word are swapped to reverse order.
func (r *RegisterCh8ctrltrigType) GetBswap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh8ctrltrigFieldBswapMask) != 0
}

// SetBswap Apply byte-swap transformation to DMA data. For byte data, this has no effect. For halfword data, the two bytes of each halfword are swapped. For word data, the four bytes of each word are swapped to reverse order.
func (r *RegisterCh8ctrltrigType) SetBswap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbfffff)|RegisterCh8ctrltrigFieldBswapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbfffff)&^RegisterCh8ctrltrigFieldBswapMask)
	}
}

const (
	RegisterCh8ctrltrigFieldSniffenShift = 23
	RegisterCh8ctrltrigFieldSniffenMask  = 0x800000
)

// GetSniffen If 1, this channel's data transfers are visible to the sniff hardware, and each transfer will advance the state of the checksum. This only applies if the sniff hardware is enabled, and has this channel selected. This allows checksum to be enabled or disabled on a per-control- block basis.
func (r *RegisterCh8ctrltrigType) GetSniffen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh8ctrltrigFieldSniffenMask) != 0
}

// SetSniffen If 1, this channel's data transfers are visible to the sniff hardware, and each transfer will advance the state of the checksum. This only applies if the sniff hardware is enabled, and has this channel selected. This allows checksum to be enabled or disabled on a per-control- block basis.
func (r *RegisterCh8ctrltrigType) SetSniffen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fffff)|RegisterCh8ctrltrigFieldSniffenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fffff)&^RegisterCh8ctrltrigFieldSniffenMask)
	}
}

const (
	RegisterCh8ctrltrigFieldBusyShift = 24
	RegisterCh8ctrltrigFieldBusyMask  = 0x1000000
)

// GetBusy This flag goes high when the channel starts a new transfer sequence, and low when the last transfer of that sequence completes. Clearing EN while BUSY is high pauses the channel, and BUSY will stay high while paused. To terminate a sequence early (and clear the BUSY flag), see CHAN_ABORT.
func (r *RegisterCh8ctrltrigType) GetBusy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh8ctrltrigFieldBusyMask) != 0
}

const (
	RegisterCh8ctrltrigFieldWriteerrorShift = 29
	RegisterCh8ctrltrigFieldWriteerrorMask  = 0x20000000
)

// GetWriteerror If 1, the channel received a write bus error. Write one to clear. WRITE_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 5 transfers later)
func (r *RegisterCh8ctrltrigType) GetWriteerror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh8ctrltrigFieldWriteerrorMask) != 0
}

// ClearWriteerror If 1, the channel received a write bus error. Write one to clear. WRITE_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 5 transfers later)
//
// ClearWriteerror clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCh8ctrltrigType) ClearWriteerror() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)|RegisterCh8ctrltrigFieldWriteerrorMask)
}

const (
	RegisterCh8ctrltrigFieldReaderrorShift = 30
	RegisterCh8ctrltrigFieldReaderrorMask  = 0x40000000
)

// GetReaderror If 1, the channel received a read bus error. Write one to clear. READ_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 3 transfers later)
func (r *RegisterCh8ctrltrigType) GetReaderror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh8ctrltrigFieldReaderrorMask) != 0
}

// ClearReaderror If 1, the channel received a read bus error. Write one to clear. READ_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 3 transfers later)
//
// ClearReaderror clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCh8ctrltrigType) ClearReaderror() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)|RegisterCh8ctrltrigFieldReaderrorMask)
}

const (
	RegisterCh8ctrltrigFieldAhberrorShift = 31
	RegisterCh8ctrltrigFieldAhberrorMask  = 0x80000000
)

// GetAhberror Logical OR of the READ_ERROR and WRITE_ERROR flags. The channel halts when it encounters any bus error, and always raises its channel IRQ flag.
func (r *RegisterCh8ctrltrigType) GetAhberror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh8ctrltrigFieldAhberrorMask) != 0
}

// RegisterCh8al1ctrlType Alias for channel 8 CTRL register
type RegisterCh8al1ctrlType uint32

func (r *RegisterCh8al1ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh8al1ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh8al1ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh8al1ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh8al1ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh8al1ctrlFieldCh8al1ctrlShift = 0
	RegisterCh8al1ctrlFieldCh8al1ctrlMask  = 0xffffffff
)

func (r *RegisterCh8al1ctrlType) GetCh8al1ctrl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh8al1ctrlFieldCh8al1ctrlMask) >> RegisterCh8al1ctrlFieldCh8al1ctrlShift)
}

func (r *RegisterCh8al1ctrlType) SetCh8al1ctrl(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh8al1ctrlFieldCh8al1ctrlMask)|(uint32(value)<<RegisterCh8al1ctrlFieldCh8al1ctrlShift))
}

// RegisterCh8al1readaddrType Alias for channel 8 READ_ADDR register
type RegisterCh8al1readaddrType uint32

func (r *RegisterCh8al1readaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh8al1readaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh8al1readaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh8al1readaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh8al1readaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh8al1readaddrFieldCh8al1readaddrShift = 0
	RegisterCh8al1readaddrFieldCh8al1readaddrMask  = 0xffffffff
)

func (r *RegisterCh8al1readaddrType) GetCh8al1readaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh8al1readaddrFieldCh8al1readaddrMask) >> RegisterCh8al1readaddrFieldCh8al1readaddrShift)
}

func (r *RegisterCh8al1readaddrType) SetCh8al1readaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh8al1readaddrFieldCh8al1readaddrMask)|(uint32(value)<<RegisterCh8al1readaddrFieldCh8al1readaddrShift))
}

// RegisterCh8al1writeaddrType Alias for channel 8 WRITE_ADDR register
type RegisterCh8al1writeaddrType uint32

func (r *RegisterCh8al1writeaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh8al1writeaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh8al1writeaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh8al1writeaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh8al1writeaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh8al1writeaddrFieldCh8al1writeaddrShift = 0
	RegisterCh8al1writeaddrFieldCh8al1writeaddrMask  = 0xffffffff
)

func (r *RegisterCh8al1writeaddrType) GetCh8al1writeaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh8al1writeaddrFieldCh8al1writeaddrMask) >> RegisterCh8al1writeaddrFieldCh8al1writeaddrShift)
}

func (r *RegisterCh8al1writeaddrType) SetCh8al1writeaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh8al1writeaddrFieldCh8al1writeaddrMask)|(uint32(value)<<RegisterCh8al1writeaddrFieldCh8al1writeaddrShift))
}

// RegisterCh8al1transcounttrigType Alias for channel 8 TRANS_COUNT register This is a trigger register (0xc). Writing a nonzero value will reload the channel counter and start the channel.
type RegisterCh8al1transcounttrigType uint32

func (r *RegisterCh8al1transcounttrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh8al1transcounttrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh8al1transcounttrigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh8al1transcounttrigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh8al1transcounttrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh8al1transcounttrigFieldCh8al1transcounttrigShift = 0
	RegisterCh8al1transcounttrigFieldCh8al1transcounttrigMask  = 0xffffffff
)

func (r *RegisterCh8al1transcounttrigType) GetCh8al1transcounttrig() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh8al1transcounttrigFieldCh8al1transcounttrigMask) >> RegisterCh8al1transcounttrigFieldCh8al1transcounttrigShift)
}

func (r *RegisterCh8al1transcounttrigType) SetCh8al1transcounttrig(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh8al1transcounttrigFieldCh8al1transcounttrigMask)|(uint32(value)<<RegisterCh8al1transcounttrigFieldCh8al1transcounttrigShift))
}

// RegisterCh8al2ctrlType Alias for channel 8 CTRL register
type RegisterCh8al2ctrlType uint32

func (r *RegisterCh8al2ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh8al2ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh8al2ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh8al2ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh8al2ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh8al2ctrlFieldCh8al2ctrlShift = 0
	RegisterCh8al2ctrlFieldCh8al2ctrlMask  = 0xffffffff
)

func (r *RegisterCh8al2ctrlType) GetCh8al2ctrl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh8al2ctrlFieldCh8al2ctrlMask) >> RegisterCh8al2ctrlFieldCh8al2ctrlShift)
}

func (r *RegisterCh8al2ctrlType) SetCh8al2ctrl(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh8al2ctrlFieldCh8al2ctrlMask)|(uint32(value)<<RegisterCh8al2ctrlFieldCh8al2ctrlShift))
}

// RegisterCh8al2transcountType Alias for channel 8 TRANS_COUNT register
type RegisterCh8al2transcountType uint32

func (r *RegisterCh8al2transcountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh8al2transcountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh8al2transcountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh8al2transcountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh8al2transcountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh8al2transcountFieldCh8al2transcountShift = 0
	RegisterCh8al2transcountFieldCh8al2transcountMask  = 0xffffffff
)

func (r *RegisterCh8al2transcountType) GetCh8al2transcount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh8al2transcountFieldCh8al2transcountMask) >> RegisterCh8al2transcountFieldCh8al2transcountShift)
}

func (r *RegisterCh8al2transcountType) SetCh8al2transcount(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh8al2transcountFieldCh8al2transcountMask)|(uint32(value)<<RegisterCh8al2transcountFieldCh8al2transcountShift))
}

// RegisterCh8al2readaddrType Alias for channel 8 READ_ADDR register
type RegisterCh8al2readaddrType uint32

func (r *RegisterCh8al2readaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh8al2readaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh8al2readaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh8al2readaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh8al2readaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh8al2readaddrFieldCh8al2readaddrShift = 0
	RegisterCh8al2readaddrFieldCh8al2readaddrMask  = 0xffffffff
)

func (r *RegisterCh8al2readaddrType) GetCh8al2readaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh8al2readaddrFieldCh8al2readaddrMask) >> RegisterCh8al2readaddrFieldCh8al2readaddrShift)
}

func (r *RegisterCh8al2readaddrType) SetCh8al2readaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh8al2readaddrFieldCh8al2readaddrMask)|(uint32(value)<<RegisterCh8al2readaddrFieldCh8al2readaddrShift))
}

// RegisterCh8al2writeaddrtrigType Alias for channel 8 WRITE_ADDR register This is a trigger register (0xc). Writing a nonzero value will reload the channel counter and start the channel.
type RegisterCh8al2writeaddrtrigType uint32

func (r *RegisterCh8al2writeaddrtrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh8al2writeaddrtrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh8al2writeaddrtrigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh8al2writeaddrtrigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh8al2writeaddrtrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh8al2writeaddrtrigFieldCh8al2writeaddrtrigShift = 0
	RegisterCh8al2writeaddrtrigFieldCh8al2writeaddrtrigMask  = 0xffffffff
)

func (r *RegisterCh8al2writeaddrtrigType) GetCh8al2writeaddrtrig() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh8al2writeaddrtrigFieldCh8al2writeaddrtrigMask) >> RegisterCh8al2writeaddrtrigFieldCh8al2writeaddrtrigShift)
}

func (r *RegisterCh8al2writeaddrtrigType) SetCh8al2writeaddrtrig(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh8al2writeaddrtrigFieldCh8al2writeaddrtrigMask)|(uint32(value)<<RegisterCh8al2writeaddrtrigFieldCh8al2writeaddrtrigShift))
}

// RegisterCh8al3ctrlType Alias for channel 8 CTRL register
type RegisterCh8al3ctrlType uint32

func (r *RegisterCh8al3ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh8al3ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh8al3ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh8al3ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh8al3ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh8al3ctrlFieldCh8al3ctrlShift = 0
	RegisterCh8al3ctrlFieldCh8al3ctrlMask  = 0xffffffff
)

func (r *RegisterCh8al3ctrlType) GetCh8al3ctrl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh8al3ctrlFieldCh8al3ctrlMask) >> RegisterCh8al3ctrlFieldCh8al3ctrlShift)
}

func (r *RegisterCh8al3ctrlType) SetCh8al3ctrl(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh8al3ctrlFieldCh8al3ctrlMask)|(uint32(value)<<RegisterCh8al3ctrlFieldCh8al3ctrlShift))
}

// RegisterCh8al3writeaddrType Alias for channel 8 WRITE_ADDR register
type RegisterCh8al3writeaddrType uint32

func (r *RegisterCh8al3writeaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh8al3writeaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh8al3writeaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh8al3writeaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh8al3writeaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh8al3writeaddrFieldCh8al3writeaddrShift = 0
	RegisterCh8al3writeaddrFieldCh8al3writeaddrMask  = 0xffffffff
)

func (r *RegisterCh8al3writeaddrType) GetCh8al3writeaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh8al3writeaddrFieldCh8al3writeaddrMask) >> RegisterCh8al3writeaddrFieldCh8al3writeaddrShift)
}

func (r *RegisterCh8al3writeaddrType) SetCh8al3writeaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh8al3writeaddrFieldCh8al3writeaddrMask)|(uint32(value)<<RegisterCh8al3writeaddrFieldCh8al3writeaddrShift))
}

// RegisterCh8al3transcountType Alias for channel 8 TRANS_COUNT register
type RegisterCh8al3transcountType uint32

func (r *RegisterCh8al3transcountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh8al3transcountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh8al3transcountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh8al3transcountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh8al3transcountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh8al3transcountFieldCh8al3transcountShift = 0
	RegisterCh8al3transcountFieldCh8al3transcountMask  = 0xffffffff
)

func (r *RegisterCh8al3transcountType) GetCh8al3transcount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh8al3transcountFieldCh8al3transcountMask) >> RegisterCh8al3transcountFieldCh8al3transcountShift)
}

func (r *RegisterCh8al3transcountType) SetCh8al3transcount(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh8al3transcountFieldCh8al3transcountMask)|(uint32(value)<<RegisterCh8al3transcountFieldCh8al3transcountShift))
}

// RegisterCh8al3readaddrtrigType Alias for channel 8 READ_ADDR register This is a trigger register (0xc). Writing a nonzero value will reload the channel counter and start the channel.
type RegisterCh8al3readaddrtrigType uint32

func (r *RegisterCh8al3readaddrtrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh8al3readaddrtrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh8al3readaddrtrigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh8al3readaddrtrigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh8al3readaddrtrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh8al3readaddrtrigFieldCh8al3readaddrtrigShift = 0
	RegisterCh8al3readaddrtrigFieldCh8al3readaddrtrigMask  = 0xffffffff
)

func (r *RegisterCh8al3readaddrtrigType) GetCh8al3readaddrtrig() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh8al3readaddrtrigFieldCh8al3readaddrtrigMask) >> RegisterCh8al3readaddrtrigFieldCh8al3readaddrtrigShift)
}

func (r *RegisterCh8al3readaddrtrigType) SetCh8al3readaddrtrig(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh8al3readaddrtrigFieldCh8al3readaddrtrigMask)|(uint32(value)<<RegisterCh8al3readaddrtrigFieldCh8al3readaddrtrigShift))
}

// RegisterCh9readaddrType DMA Channel 9 Read Address pointer
type RegisterCh9readaddrType uint32

func (r *RegisterCh9readaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh9readaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh9readaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh9readaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh9readaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh9readaddrFieldCh9readaddrShift = 0
	RegisterCh9readaddrFieldCh9readaddrMask  = 0xffffffff
)

// GetCh9readaddr This register updates automatically each time a read completes. The current value is the next address to be read by this channel.
func (r *RegisterCh9readaddrType) GetCh9readaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh9readaddrFieldCh9readaddrMask) >> RegisterCh9readaddrFieldCh9readaddrShift)
}

// SetCh9readaddr This register updates automatically each time a read completes. The current value is the next address to be read by this channel.
func (r *RegisterCh9readaddrType) SetCh9readaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh9readaddrFieldCh9readaddrMask)|(uint32(value)<<RegisterCh9readaddrFieldCh9readaddrShift))
}

// RegisterCh9writeaddrType DMA Channel 9 Write Address pointer
type RegisterCh9writeaddrType uint32

func (r *RegisterCh9writeaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh9writeaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh9writeaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh9writeaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh9writeaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh9writeaddrFieldCh9writeaddrShift = 0
	RegisterCh9writeaddrFieldCh9writeaddrMask  = 0xffffffff
)

// GetCh9writeaddr This register updates automatically each time a write completes. The current value is the next address to be written by this channel.
func (r *RegisterCh9writeaddrType) GetCh9writeaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh9writeaddrFieldCh9writeaddrMask) >> RegisterCh9writeaddrFieldCh9writeaddrShift)
}

// SetCh9writeaddr This register updates automatically each time a write completes. The current value is the next address to be written by this channel.
func (r *RegisterCh9writeaddrType) SetCh9writeaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh9writeaddrFieldCh9writeaddrMask)|(uint32(value)<<RegisterCh9writeaddrFieldCh9writeaddrShift))
}

// RegisterCh9transcountType DMA Channel 9 Transfer Count
type RegisterCh9transcountType uint32

func (r *RegisterCh9transcountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh9transcountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh9transcountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh9transcountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh9transcountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh9transcountFieldCh9transcountShift = 0
	RegisterCh9transcountFieldCh9transcountMask  = 0xffffffff
)

// GetCh9transcount Program the number of bus transfers a channel will perform before halting. Note that, if transfers are larger than one byte in size, this is not equal to the number of bytes transferred (see CTRL_DATA_SIZE). When the channel is active, reading this register shows the number of transfers remaining, updating automatically each time a write transfer completes. Writing this register sets the RELOAD value for the transfer counter. Each time this channel is triggered, the RELOAD value is copied into the live transfer counter. The channel can be started multiple times, and will perform the same number of transfers each time, as programmed by most recent write. The RELOAD value can be observed at CHx_DBG_TCR. If TRANS_COUNT is used as a trigger, the written value is used immediately as the length of the new transfer sequence, as well as being written to RELOAD.
func (r *RegisterCh9transcountType) GetCh9transcount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh9transcountFieldCh9transcountMask) >> RegisterCh9transcountFieldCh9transcountShift)
}

// SetCh9transcount Program the number of bus transfers a channel will perform before halting. Note that, if transfers are larger than one byte in size, this is not equal to the number of bytes transferred (see CTRL_DATA_SIZE). When the channel is active, reading this register shows the number of transfers remaining, updating automatically each time a write transfer completes. Writing this register sets the RELOAD value for the transfer counter. Each time this channel is triggered, the RELOAD value is copied into the live transfer counter. The channel can be started multiple times, and will perform the same number of transfers each time, as programmed by most recent write. The RELOAD value can be observed at CHx_DBG_TCR. If TRANS_COUNT is used as a trigger, the written value is used immediately as the length of the new transfer sequence, as well as being written to RELOAD.
func (r *RegisterCh9transcountType) SetCh9transcount(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh9transcountFieldCh9transcountMask)|(uint32(value)<<RegisterCh9transcountFieldCh9transcountShift))
}

// RegisterCh9ctrltrigType DMA Channel 9 Control and Status
type RegisterCh9ctrltrigType uint32

func (r *RegisterCh9ctrltrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh9ctrltrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCh9ctrltrigType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCh9ctrltrigType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)&^mask)
}

func (r *RegisterCh9ctrltrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh9ctrltrigFieldEnShift = 0
	RegisterCh9ctrltrigFieldEnMask  = 0x1
)

// GetEn DMA Channel Enable. When 1, the channel will respond to triggering events, which will cause it to become BUSY and start transferring data. When 0, the channel will ignore triggers, stop issuing transfers, and pause the current transfer sequence (i.e. BUSY will remain high if already high)
func (r *RegisterCh9ctrltrigType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh9ctrltrigFieldEnMask) != 0
}

// SetEn DMA Channel Enable. When 1, the channel will respond to triggering events, which will cause it to become BUSY and start transferring data. When 0, the channel will ignore triggers, stop issuing transfers, and pause the current transfer sequence (i.e. BUSY will remain high if already high)
func (r *RegisterCh9ctrltrigType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffe)|RegisterCh9ctrltrigFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffe)&^RegisterCh9ctrltrigFieldEnMask)
	}
}

const (
	RegisterCh9ctrltrigFieldHighpriorityShift = 1
	RegisterCh9ctrltrigFieldHighpriorityMask  = 0x2
)

// GetHighpriority HIGH_PRIORITY gives a channel preferential treatment in issue scheduling: in each scheduling round, all high priority channels are considered first, and then only a single low priority channel, before returning to the high priority channels. This only affects the order in which the DMA schedules channels. The DMA's bus priority is not changed. If the DMA is not saturated then a low priority channel will see no loss of throughput.
func (r *RegisterCh9ctrltrigType) GetHighpriority() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh9ctrltrigFieldHighpriorityMask) != 0
}

// SetHighpriority HIGH_PRIORITY gives a channel preferential treatment in issue scheduling: in each scheduling round, all high priority channels are considered first, and then only a single low priority channel, before returning to the high priority channels. This only affects the order in which the DMA schedules channels. The DMA's bus priority is not changed. If the DMA is not saturated then a low priority channel will see no loss of throughput.
func (r *RegisterCh9ctrltrigType) SetHighpriority(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffd)|RegisterCh9ctrltrigFieldHighpriorityMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffd)&^RegisterCh9ctrltrigFieldHighpriorityMask)
	}
}

type RegisterCh9ctrltrigFieldData_sizeEnumType uint8

const (
	RegisterCh9ctrltrigFieldDatasizeEnumSize_byte     RegisterCh9ctrltrigFieldData_sizeEnumType = 0x0
	RegisterCh9ctrltrigFieldDatasizeEnumSize_halfword RegisterCh9ctrltrigFieldData_sizeEnumType = 0x1
	RegisterCh9ctrltrigFieldDatasizeEnumSize_word     RegisterCh9ctrltrigFieldData_sizeEnumType = 0x2

	RegisterCh9ctrltrigFieldDatasizeShift = 2
	RegisterCh9ctrltrigFieldDatasizeMask  = 0xc
)

// GetDatasize Set the size of each bus transfer (byte/halfword/word). READ_ADDR and WRITE_ADDR advance by this amount (1/2/4 bytes) with each transfer.
func (r *RegisterCh9ctrltrigType) GetDatasize() RegisterCh9ctrltrigFieldData_sizeEnumType {
	return RegisterCh9ctrltrigFieldData_sizeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh9ctrltrigFieldDatasizeMask) >> RegisterCh9ctrltrigFieldDatasizeShift)
}

// SetDatasize Set the size of each bus transfer (byte/halfword/word). READ_ADDR and WRITE_ADDR advance by this amount (1/2/4 bytes) with each transfer.
func (r *RegisterCh9ctrltrigType) SetDatasize(value RegisterCh9ctrltrigFieldData_sizeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffff3)|(uint32(value)<<RegisterCh9ctrltrigFieldDatasizeShift))
}

const (
	RegisterCh9ctrltrigFieldIncrreadShift = 4
	RegisterCh9ctrltrigFieldIncrreadMask  = 0x10
)

// GetIncrread If 1, the read address increments with each transfer. If 0, each read is directed to the same, initial address. Generally this should be disabled for peripheral-to-memory transfers.
func (r *RegisterCh9ctrltrigType) GetIncrread() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh9ctrltrigFieldIncrreadMask) != 0
}

// SetIncrread If 1, the read address increments with each transfer. If 0, each read is directed to the same, initial address. Generally this should be disabled for peripheral-to-memory transfers.
func (r *RegisterCh9ctrltrigType) SetIncrread(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffef)|RegisterCh9ctrltrigFieldIncrreadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffef)&^RegisterCh9ctrltrigFieldIncrreadMask)
	}
}

const (
	RegisterCh9ctrltrigFieldIncrwriteShift = 5
	RegisterCh9ctrltrigFieldIncrwriteMask  = 0x20
)

// GetIncrwrite If 1, the write address increments with each transfer. If 0, each write is directed to the same, initial address. Generally this should be disabled for memory-to-peripheral transfers.
func (r *RegisterCh9ctrltrigType) GetIncrwrite() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh9ctrltrigFieldIncrwriteMask) != 0
}

// SetIncrwrite If 1, the write address increments with each transfer. If 0, each write is directed to the same, initial address. Generally this should be disabled for memory-to-peripheral transfers.
func (r *RegisterCh9ctrltrigType) SetIncrwrite(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffdf)|RegisterCh9ctrltrigFieldIncrwriteMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffdf)&^RegisterCh9ctrltrigFieldIncrwriteMask)
	}
}

type RegisterCh9ctrltrigFieldRing_sizeEnumType uint8

const (
	RegisterCh9ctrltrigFieldRingsizeEnumRing_none RegisterCh9ctrltrigFieldRing_sizeEnumType = 0x0

	RegisterCh9ctrltrigFieldRingsizeShift = 6
	RegisterCh9ctrltrigFieldRingsizeMask  = 0x3c0
)

// GetRingsize Size of address wrap region. If 0, don't wrap. For values n > 0, only the lower n bits of the address will change. This wraps the address on a (1 << n) byte boundary, facilitating access to naturally-aligned ring buffers. Ring sizes between 2 and 32768 bytes are possible. This can apply to either read or write addresses, based on value of RING_SEL.
func (r *RegisterCh9ctrltrigType) GetRingsize() RegisterCh9ctrltrigFieldRing_sizeEnumType {
	return RegisterCh9ctrltrigFieldRing_sizeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh9ctrltrigFieldRingsizeMask) >> RegisterCh9ctrltrigFieldRingsizeShift)
}

// SetRingsize Size of address wrap region. If 0, don't wrap. For values n > 0, only the lower n bits of the address will change. This wraps the address on a (1 << n) byte boundary, facilitating access to naturally-aligned ring buffers. Ring sizes between 2 and 32768 bytes are possible. This can apply to either read or write addresses, based on value of RING_SEL.
func (r *RegisterCh9ctrltrigType) SetRingsize(value RegisterCh9ctrltrigFieldRing_sizeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffc3f)|(uint32(value)<<RegisterCh9ctrltrigFieldRingsizeShift))
}

const (
	RegisterCh9ctrltrigFieldRingselShift = 10
	RegisterCh9ctrltrigFieldRingselMask  = 0x400
)

// GetRingsel Select whether RING_SIZE applies to read or write addresses. If 0, read addresses are wrapped on a (1 << RING_SIZE) boundary. If 1, write addresses are wrapped.
func (r *RegisterCh9ctrltrigType) GetRingsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh9ctrltrigFieldRingselMask) != 0
}

// SetRingsel Select whether RING_SIZE applies to read or write addresses. If 0, read addresses are wrapped on a (1 << RING_SIZE) boundary. If 1, write addresses are wrapped.
func (r *RegisterCh9ctrltrigType) SetRingsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffbff)|RegisterCh9ctrltrigFieldRingselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffbff)&^RegisterCh9ctrltrigFieldRingselMask)
	}
}

const (
	RegisterCh9ctrltrigFieldChaintoShift = 11
	RegisterCh9ctrltrigFieldChaintoMask  = 0x7800
)

// GetChainto When this channel completes, it will trigger the channel indicated by CHAIN_TO. Disable by setting CHAIN_TO = _(this channel)_.
func (r *RegisterCh9ctrltrigType) GetChainto() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh9ctrltrigFieldChaintoMask) >> RegisterCh9ctrltrigFieldChaintoShift)
}

// SetChainto When this channel completes, it will trigger the channel indicated by CHAIN_TO. Disable by setting CHAIN_TO = _(this channel)_.
func (r *RegisterCh9ctrltrigType) SetChainto(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xff87ff)|(uint32(value)<<RegisterCh9ctrltrigFieldChaintoShift))
}

type RegisterCh9ctrltrigFieldTreq_selEnumType uint8

const (
	// RegisterCh9ctrltrigFieldTreqselEnumPio0_tx0 Select PIO0's TX FIFO 0 as TREQ
	RegisterCh9ctrltrigFieldTreqselEnumPio0_tx0 RegisterCh9ctrltrigFieldTreq_selEnumType = 0x0

	// RegisterCh9ctrltrigFieldTreqselEnumPio0_tx1 Select PIO0's TX FIFO 1 as TREQ
	RegisterCh9ctrltrigFieldTreqselEnumPio0_tx1 RegisterCh9ctrltrigFieldTreq_selEnumType = 0x1

	// RegisterCh9ctrltrigFieldTreqselEnumPio0_tx2 Select PIO0's TX FIFO 2 as TREQ
	RegisterCh9ctrltrigFieldTreqselEnumPio0_tx2 RegisterCh9ctrltrigFieldTreq_selEnumType = 0x2

	// RegisterCh9ctrltrigFieldTreqselEnumPio0_tx3 Select PIO0's TX FIFO 3 as TREQ
	RegisterCh9ctrltrigFieldTreqselEnumPio0_tx3 RegisterCh9ctrltrigFieldTreq_selEnumType = 0x3

	// RegisterCh9ctrltrigFieldTreqselEnumPio0_rx0 Select PIO0's RX FIFO 0 as TREQ
	RegisterCh9ctrltrigFieldTreqselEnumPio0_rx0 RegisterCh9ctrltrigFieldTreq_selEnumType = 0x4

	// RegisterCh9ctrltrigFieldTreqselEnumPio0_rx1 Select PIO0's RX FIFO 1 as TREQ
	RegisterCh9ctrltrigFieldTreqselEnumPio0_rx1 RegisterCh9ctrltrigFieldTreq_selEnumType = 0x5

	// RegisterCh9ctrltrigFieldTreqselEnumPio0_rx2 Select PIO0's RX FIFO 2 as TREQ
	RegisterCh9ctrltrigFieldTreqselEnumPio0_rx2 RegisterCh9ctrltrigFieldTreq_selEnumType = 0x6

	// RegisterCh9ctrltrigFieldTreqselEnumPio0_rx3 Select PIO0's RX FIFO 3 as TREQ
	RegisterCh9ctrltrigFieldTreqselEnumPio0_rx3 RegisterCh9ctrltrigFieldTreq_selEnumType = 0x7

	// RegisterCh9ctrltrigFieldTreqselEnumPio1_tx0 Select PIO1's TX FIFO 0 as TREQ
	RegisterCh9ctrltrigFieldTreqselEnumPio1_tx0 RegisterCh9ctrltrigFieldTreq_selEnumType = 0x8

	// RegisterCh9ctrltrigFieldTreqselEnumPio1_tx1 Select PIO1's TX FIFO 1 as TREQ
	RegisterCh9ctrltrigFieldTreqselEnumPio1_tx1 RegisterCh9ctrltrigFieldTreq_selEnumType = 0x9

	// RegisterCh9ctrltrigFieldTreqselEnumPio1_tx2 Select PIO1's TX FIFO 2 as TREQ
	RegisterCh9ctrltrigFieldTreqselEnumPio1_tx2 RegisterCh9ctrltrigFieldTreq_selEnumType = 0xa

	// RegisterCh9ctrltrigFieldTreqselEnumPio1_tx3 Select PIO1's TX FIFO 3 as TREQ
	RegisterCh9ctrltrigFieldTreqselEnumPio1_tx3 RegisterCh9ctrltrigFieldTreq_selEnumType = 0xb

	// RegisterCh9ctrltrigFieldTreqselEnumPio1_rx0 Select PIO1's RX FIFO 0 as TREQ
	RegisterCh9ctrltrigFieldTreqselEnumPio1_rx0 RegisterCh9ctrltrigFieldTreq_selEnumType = 0xc

	// RegisterCh9ctrltrigFieldTreqselEnumPio1_rx1 Select PIO1's RX FIFO 1 as TREQ
	RegisterCh9ctrltrigFieldTreqselEnumPio1_rx1 RegisterCh9ctrltrigFieldTreq_selEnumType = 0xd

	// RegisterCh9ctrltrigFieldTreqselEnumPio1_rx2 Select PIO1's RX FIFO 2 as TREQ
	RegisterCh9ctrltrigFieldTreqselEnumPio1_rx2 RegisterCh9ctrltrigFieldTreq_selEnumType = 0xe

	// RegisterCh9ctrltrigFieldTreqselEnumPio1_rx3 Select PIO1's RX FIFO 3 as TREQ
	RegisterCh9ctrltrigFieldTreqselEnumPio1_rx3 RegisterCh9ctrltrigFieldTreq_selEnumType = 0xf

	// RegisterCh9ctrltrigFieldTreqselEnumSpi0_tx Select SPI0's TX FIFO as TREQ
	RegisterCh9ctrltrigFieldTreqselEnumSpi0_tx RegisterCh9ctrltrigFieldTreq_selEnumType = 0x10

	// RegisterCh9ctrltrigFieldTreqselEnumSpi0_rx Select SPI0's RX FIFO as TREQ
	RegisterCh9ctrltrigFieldTreqselEnumSpi0_rx RegisterCh9ctrltrigFieldTreq_selEnumType = 0x11

	// RegisterCh9ctrltrigFieldTreqselEnumSpi1_tx Select SPI1's TX FIFO as TREQ
	RegisterCh9ctrltrigFieldTreqselEnumSpi1_tx RegisterCh9ctrltrigFieldTreq_selEnumType = 0x12

	// RegisterCh9ctrltrigFieldTreqselEnumSpi1_rx Select SPI1's RX FIFO as TREQ
	RegisterCh9ctrltrigFieldTreqselEnumSpi1_rx RegisterCh9ctrltrigFieldTreq_selEnumType = 0x13

	// RegisterCh9ctrltrigFieldTreqselEnumUart0_tx Select UART0's TX FIFO as TREQ
	RegisterCh9ctrltrigFieldTreqselEnumUart0_tx RegisterCh9ctrltrigFieldTreq_selEnumType = 0x14

	// RegisterCh9ctrltrigFieldTreqselEnumUart0_rx Select UART0's RX FIFO as TREQ
	RegisterCh9ctrltrigFieldTreqselEnumUart0_rx RegisterCh9ctrltrigFieldTreq_selEnumType = 0x15

	// RegisterCh9ctrltrigFieldTreqselEnumUart1_tx Select UART1's TX FIFO as TREQ
	RegisterCh9ctrltrigFieldTreqselEnumUart1_tx RegisterCh9ctrltrigFieldTreq_selEnumType = 0x16

	// RegisterCh9ctrltrigFieldTreqselEnumUart1_rx Select UART1's RX FIFO as TREQ
	RegisterCh9ctrltrigFieldTreqselEnumUart1_rx RegisterCh9ctrltrigFieldTreq_selEnumType = 0x17

	// RegisterCh9ctrltrigFieldTreqselEnumPwm_wrap0 Select PWM Counter 0's Wrap Value as TREQ
	RegisterCh9ctrltrigFieldTreqselEnumPwm_wrap0 RegisterCh9ctrltrigFieldTreq_selEnumType = 0x18

	// RegisterCh9ctrltrigFieldTreqselEnumPwm_wrap1 Select PWM Counter 1's Wrap Value as TREQ
	RegisterCh9ctrltrigFieldTreqselEnumPwm_wrap1 RegisterCh9ctrltrigFieldTreq_selEnumType = 0x19

	// RegisterCh9ctrltrigFieldTreqselEnumPwm_wrap2 Select PWM Counter 2's Wrap Value as TREQ
	RegisterCh9ctrltrigFieldTreqselEnumPwm_wrap2 RegisterCh9ctrltrigFieldTreq_selEnumType = 0x1a

	// RegisterCh9ctrltrigFieldTreqselEnumPwm_wrap3 Select PWM Counter 3's Wrap Value as TREQ
	RegisterCh9ctrltrigFieldTreqselEnumPwm_wrap3 RegisterCh9ctrltrigFieldTreq_selEnumType = 0x1b

	// RegisterCh9ctrltrigFieldTreqselEnumPwm_wrap4 Select PWM Counter 4's Wrap Value as TREQ
	RegisterCh9ctrltrigFieldTreqselEnumPwm_wrap4 RegisterCh9ctrltrigFieldTreq_selEnumType = 0x1c

	// RegisterCh9ctrltrigFieldTreqselEnumPwm_wrap5 Select PWM Counter 5's Wrap Value as TREQ
	RegisterCh9ctrltrigFieldTreqselEnumPwm_wrap5 RegisterCh9ctrltrigFieldTreq_selEnumType = 0x1d

	// RegisterCh9ctrltrigFieldTreqselEnumPwm_wrap6 Select PWM Counter 6's Wrap Value as TREQ
	RegisterCh9ctrltrigFieldTreqselEnumPwm_wrap6 RegisterCh9ctrltrigFieldTreq_selEnumType = 0x1e

	// RegisterCh9ctrltrigFieldTreqselEnumPwm_wrap7 Select PWM Counter 7's Wrap Value as TREQ
	RegisterCh9ctrltrigFieldTreqselEnumPwm_wrap7 RegisterCh9ctrltrigFieldTreq_selEnumType = 0x1f

	// RegisterCh9ctrltrigFieldTreqselEnumI2c0_tx Select I2C0's TX FIFO as TREQ
	RegisterCh9ctrltrigFieldTreqselEnumI2c0_tx RegisterCh9ctrltrigFieldTreq_selEnumType = 0x20

	// RegisterCh9ctrltrigFieldTreqselEnumI2c0_rx Select I2C0's RX FIFO as TREQ
	RegisterCh9ctrltrigFieldTreqselEnumI2c0_rx RegisterCh9ctrltrigFieldTreq_selEnumType = 0x21

	// RegisterCh9ctrltrigFieldTreqselEnumI2c1_tx Select I2C1's TX FIFO as TREQ
	RegisterCh9ctrltrigFieldTreqselEnumI2c1_tx RegisterCh9ctrltrigFieldTreq_selEnumType = 0x22

	// RegisterCh9ctrltrigFieldTreqselEnumI2c1_rx Select I2C1's RX FIFO as TREQ
	RegisterCh9ctrltrigFieldTreqselEnumI2c1_rx RegisterCh9ctrltrigFieldTreq_selEnumType = 0x23

	// RegisterCh9ctrltrigFieldTreqselEnumAdc Select the ADC as TREQ
	RegisterCh9ctrltrigFieldTreqselEnumAdc RegisterCh9ctrltrigFieldTreq_selEnumType = 0x24

	// RegisterCh9ctrltrigFieldTreqselEnumXip_stream Select the XIP Streaming FIFO as TREQ
	RegisterCh9ctrltrigFieldTreqselEnumXip_stream RegisterCh9ctrltrigFieldTreq_selEnumType = 0x25

	// RegisterCh9ctrltrigFieldTreqselEnumXip_ssitx Select the XIP SSI TX FIFO as TREQ
	RegisterCh9ctrltrigFieldTreqselEnumXip_ssitx RegisterCh9ctrltrigFieldTreq_selEnumType = 0x26

	// RegisterCh9ctrltrigFieldTreqselEnumXip_ssirx Select the XIP SSI RX FIFO as TREQ
	RegisterCh9ctrltrigFieldTreqselEnumXip_ssirx RegisterCh9ctrltrigFieldTreq_selEnumType = 0x27

	// RegisterCh9ctrltrigFieldTreqselEnumTimer0 Select Timer 0 as TREQ
	RegisterCh9ctrltrigFieldTreqselEnumTimer0 RegisterCh9ctrltrigFieldTreq_selEnumType = 0x3b

	// RegisterCh9ctrltrigFieldTreqselEnumTimer1 Select Timer 1 as TREQ
	RegisterCh9ctrltrigFieldTreqselEnumTimer1 RegisterCh9ctrltrigFieldTreq_selEnumType = 0x3c

	// RegisterCh9ctrltrigFieldTreqselEnumTimer2 Select Timer 2 as TREQ (Optional)
	RegisterCh9ctrltrigFieldTreqselEnumTimer2 RegisterCh9ctrltrigFieldTreq_selEnumType = 0x3d

	// RegisterCh9ctrltrigFieldTreqselEnumTimer3 Select Timer 3 as TREQ (Optional)
	RegisterCh9ctrltrigFieldTreqselEnumTimer3 RegisterCh9ctrltrigFieldTreq_selEnumType = 0x3e

	// RegisterCh9ctrltrigFieldTreqselEnumPermanent Permanent request, for unpaced transfers.
	RegisterCh9ctrltrigFieldTreqselEnumPermanent RegisterCh9ctrltrigFieldTreq_selEnumType = 0x3f

	RegisterCh9ctrltrigFieldTreqselShift = 15
	RegisterCh9ctrltrigFieldTreqselMask  = 0x1f8000
)

// GetTreqsel Select a Transfer Request signal. The channel uses the transfer request signal to pace its data transfer rate. Sources for TREQ signals are internal (TIMERS) or external (DREQ, a Data Request from the system). 0x0 to 0x3a -> select DREQ n as TREQ
func (r *RegisterCh9ctrltrigType) GetTreqsel() RegisterCh9ctrltrigFieldTreq_selEnumType {
	return RegisterCh9ctrltrigFieldTreq_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh9ctrltrigFieldTreqselMask) >> RegisterCh9ctrltrigFieldTreqselShift)
}

// SetTreqsel Select a Transfer Request signal. The channel uses the transfer request signal to pace its data transfer rate. Sources for TREQ signals are internal (TIMERS) or external (DREQ, a Data Request from the system). 0x0 to 0x3a -> select DREQ n as TREQ
func (r *RegisterCh9ctrltrigType) SetTreqsel(value RegisterCh9ctrltrigFieldTreq_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xe07fff)|(uint32(value)<<RegisterCh9ctrltrigFieldTreqselShift))
}

const (
	RegisterCh9ctrltrigFieldIrqquietShift = 21
	RegisterCh9ctrltrigFieldIrqquietMask  = 0x200000
)

// GetIrqquiet In QUIET mode, the channel does not generate IRQs at the end of every transfer block. Instead, an IRQ is raised when NULL is written to a trigger register, indicating the end of a control block chain. This reduces the number of interrupts to be serviced by the CPU when transferring a DMA chain of many small control blocks.
func (r *RegisterCh9ctrltrigType) GetIrqquiet() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh9ctrltrigFieldIrqquietMask) != 0
}

// SetIrqquiet In QUIET mode, the channel does not generate IRQs at the end of every transfer block. Instead, an IRQ is raised when NULL is written to a trigger register, indicating the end of a control block chain. This reduces the number of interrupts to be serviced by the CPU when transferring a DMA chain of many small control blocks.
func (r *RegisterCh9ctrltrigType) SetIrqquiet(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdfffff)|RegisterCh9ctrltrigFieldIrqquietMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdfffff)&^RegisterCh9ctrltrigFieldIrqquietMask)
	}
}

const (
	RegisterCh9ctrltrigFieldBswapShift = 22
	RegisterCh9ctrltrigFieldBswapMask  = 0x400000
)

// GetBswap Apply byte-swap transformation to DMA data. For byte data, this has no effect. For halfword data, the two bytes of each halfword are swapped. For word data, the four bytes of each word are swapped to reverse order.
func (r *RegisterCh9ctrltrigType) GetBswap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh9ctrltrigFieldBswapMask) != 0
}

// SetBswap Apply byte-swap transformation to DMA data. For byte data, this has no effect. For halfword data, the two bytes of each halfword are swapped. For word data, the four bytes of each word are swapped to reverse order.
func (r *RegisterCh9ctrltrigType) SetBswap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbfffff)|RegisterCh9ctrltrigFieldBswapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbfffff)&^RegisterCh9ctrltrigFieldBswapMask)
	}
}

const (
	RegisterCh9ctrltrigFieldSniffenShift = 23
	RegisterCh9ctrltrigFieldSniffenMask  = 0x800000
)

// GetSniffen If 1, this channel's data transfers are visible to the sniff hardware, and each transfer will advance the state of the checksum. This only applies if the sniff hardware is enabled, and has this channel selected. This allows checksum to be enabled or disabled on a per-control- block basis.
func (r *RegisterCh9ctrltrigType) GetSniffen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh9ctrltrigFieldSniffenMask) != 0
}

// SetSniffen If 1, this channel's data transfers are visible to the sniff hardware, and each transfer will advance the state of the checksum. This only applies if the sniff hardware is enabled, and has this channel selected. This allows checksum to be enabled or disabled on a per-control- block basis.
func (r *RegisterCh9ctrltrigType) SetSniffen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fffff)|RegisterCh9ctrltrigFieldSniffenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fffff)&^RegisterCh9ctrltrigFieldSniffenMask)
	}
}

const (
	RegisterCh9ctrltrigFieldBusyShift = 24
	RegisterCh9ctrltrigFieldBusyMask  = 0x1000000
)

// GetBusy This flag goes high when the channel starts a new transfer sequence, and low when the last transfer of that sequence completes. Clearing EN while BUSY is high pauses the channel, and BUSY will stay high while paused. To terminate a sequence early (and clear the BUSY flag), see CHAN_ABORT.
func (r *RegisterCh9ctrltrigType) GetBusy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh9ctrltrigFieldBusyMask) != 0
}

const (
	RegisterCh9ctrltrigFieldWriteerrorShift = 29
	RegisterCh9ctrltrigFieldWriteerrorMask  = 0x20000000
)

// GetWriteerror If 1, the channel received a write bus error. Write one to clear. WRITE_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 5 transfers later)
func (r *RegisterCh9ctrltrigType) GetWriteerror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh9ctrltrigFieldWriteerrorMask) != 0
}

// ClearWriteerror If 1, the channel received a write bus error. Write one to clear. WRITE_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 5 transfers later)
//
// ClearWriteerror clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCh9ctrltrigType) ClearWriteerror() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)|RegisterCh9ctrltrigFieldWriteerrorMask)
}

const (
	RegisterCh9ctrltrigFieldReaderrorShift = 30
	RegisterCh9ctrltrigFieldReaderrorMask  = 0x40000000
)

// GetReaderror If 1, the channel received a read bus error. Write one to clear. READ_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 3 transfers later)
func (r *RegisterCh9ctrltrigType) GetReaderror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh9ctrltrigFieldReaderrorMask) != 0
}

// ClearReaderror If 1, the channel received a read bus error. Write one to clear. READ_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 3 transfers later)
//
// ClearReaderror clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCh9ctrltrigType) ClearReaderror() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)|RegisterCh9ctrltrigFieldReaderrorMask)
}

const (
	RegisterCh9ctrltrigFieldAhberrorShift = 31
	RegisterCh9ctrltrigFieldAhberrorMask  = 0x80000000
)

// GetAhberror Logical OR of the READ_ERROR and WRITE_ERROR flags. The channel halts when it encounters any bus error, and always raises its channel IRQ flag.
func (r *RegisterCh9ctrltrigType) GetAhberror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh9ctrltrigFieldAhberrorMask) != 0
}

// RegisterCh9al1ctrlType Alias for channel 9 CTRL register
type RegisterCh9al1ctrlType uint32

func (r *RegisterCh9al1ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh9al1ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh9al1ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh9al1ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh9al1ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh9al1ctrlFieldCh9al1ctrlShift = 0
	RegisterCh9al1ctrlFieldCh9al1ctrlMask  = 0xffffffff
)

func (r *RegisterCh9al1ctrlType) GetCh9al1ctrl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh9al1ctrlFieldCh9al1ctrlMask) >> RegisterCh9al1ctrlFieldCh9al1ctrlShift)
}

func (r *RegisterCh9al1ctrlType) SetCh9al1ctrl(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh9al1ctrlFieldCh9al1ctrlMask)|(uint32(value)<<RegisterCh9al1ctrlFieldCh9al1ctrlShift))
}

// RegisterCh9al1readaddrType Alias for channel 9 READ_ADDR register
type RegisterCh9al1readaddrType uint32

func (r *RegisterCh9al1readaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh9al1readaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh9al1readaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh9al1readaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh9al1readaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh9al1readaddrFieldCh9al1readaddrShift = 0
	RegisterCh9al1readaddrFieldCh9al1readaddrMask  = 0xffffffff
)

func (r *RegisterCh9al1readaddrType) GetCh9al1readaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh9al1readaddrFieldCh9al1readaddrMask) >> RegisterCh9al1readaddrFieldCh9al1readaddrShift)
}

func (r *RegisterCh9al1readaddrType) SetCh9al1readaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh9al1readaddrFieldCh9al1readaddrMask)|(uint32(value)<<RegisterCh9al1readaddrFieldCh9al1readaddrShift))
}

// RegisterCh9al1writeaddrType Alias for channel 9 WRITE_ADDR register
type RegisterCh9al1writeaddrType uint32

func (r *RegisterCh9al1writeaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh9al1writeaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh9al1writeaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh9al1writeaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh9al1writeaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh9al1writeaddrFieldCh9al1writeaddrShift = 0
	RegisterCh9al1writeaddrFieldCh9al1writeaddrMask  = 0xffffffff
)

func (r *RegisterCh9al1writeaddrType) GetCh9al1writeaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh9al1writeaddrFieldCh9al1writeaddrMask) >> RegisterCh9al1writeaddrFieldCh9al1writeaddrShift)
}

func (r *RegisterCh9al1writeaddrType) SetCh9al1writeaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh9al1writeaddrFieldCh9al1writeaddrMask)|(uint32(value)<<RegisterCh9al1writeaddrFieldCh9al1writeaddrShift))
}

// RegisterCh9al1transcounttrigType Alias for channel 9 TRANS_COUNT register This is a trigger register (0xc). Writing a nonzero value will reload the channel counter and start the channel.
type RegisterCh9al1transcounttrigType uint32

func (r *RegisterCh9al1transcounttrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh9al1transcounttrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh9al1transcounttrigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh9al1transcounttrigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh9al1transcounttrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh9al1transcounttrigFieldCh9al1transcounttrigShift = 0
	RegisterCh9al1transcounttrigFieldCh9al1transcounttrigMask  = 0xffffffff
)

func (r *RegisterCh9al1transcounttrigType) GetCh9al1transcounttrig() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh9al1transcounttrigFieldCh9al1transcounttrigMask) >> RegisterCh9al1transcounttrigFieldCh9al1transcounttrigShift)
}

func (r *RegisterCh9al1transcounttrigType) SetCh9al1transcounttrig(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh9al1transcounttrigFieldCh9al1transcounttrigMask)|(uint32(value)<<RegisterCh9al1transcounttrigFieldCh9al1transcounttrigShift))
}

// RegisterCh9al2ctrlType Alias for channel 9 CTRL register
type RegisterCh9al2ctrlType uint32

func (r *RegisterCh9al2ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh9al2ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh9al2ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh9al2ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh9al2ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh9al2ctrlFieldCh9al2ctrlShift = 0
	RegisterCh9al2ctrlFieldCh9al2ctrlMask  = 0xffffffff
)

func (r *RegisterCh9al2ctrlType) GetCh9al2ctrl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh9al2ctrlFieldCh9al2ctrlMask) >> RegisterCh9al2ctrlFieldCh9al2ctrlShift)
}

func (r *RegisterCh9al2ctrlType) SetCh9al2ctrl(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh9al2ctrlFieldCh9al2ctrlMask)|(uint32(value)<<RegisterCh9al2ctrlFieldCh9al2ctrlShift))
}

// RegisterCh9al2transcountType Alias for channel 9 TRANS_COUNT register
type RegisterCh9al2transcountType uint32

func (r *RegisterCh9al2transcountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh9al2transcountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh9al2transcountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh9al2transcountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh9al2transcountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh9al2transcountFieldCh9al2transcountShift = 0
	RegisterCh9al2transcountFieldCh9al2transcountMask  = 0xffffffff
)

func (r *RegisterCh9al2transcountType) GetCh9al2transcount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh9al2transcountFieldCh9al2transcountMask) >> RegisterCh9al2transcountFieldCh9al2transcountShift)
}

func (r *RegisterCh9al2transcountType) SetCh9al2transcount(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh9al2transcountFieldCh9al2transcountMask)|(uint32(value)<<RegisterCh9al2transcountFieldCh9al2transcountShift))
}

// RegisterCh9al2readaddrType Alias for channel 9 READ_ADDR register
type RegisterCh9al2readaddrType uint32

func (r *RegisterCh9al2readaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh9al2readaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh9al2readaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh9al2readaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh9al2readaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh9al2readaddrFieldCh9al2readaddrShift = 0
	RegisterCh9al2readaddrFieldCh9al2readaddrMask  = 0xffffffff
)

func (r *RegisterCh9al2readaddrType) GetCh9al2readaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh9al2readaddrFieldCh9al2readaddrMask) >> RegisterCh9al2readaddrFieldCh9al2readaddrShift)
}

func (r *RegisterCh9al2readaddrType) SetCh9al2readaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh9al2readaddrFieldCh9al2readaddrMask)|(uint32(value)<<RegisterCh9al2readaddrFieldCh9al2readaddrShift))
}

// RegisterCh9al2writeaddrtrigType Alias for channel 9 WRITE_ADDR register This is a trigger register (0xc). Writing a nonzero value will reload the channel counter and start the channel.
type RegisterCh9al2writeaddrtrigType uint32

func (r *RegisterCh9al2writeaddrtrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh9al2writeaddrtrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh9al2writeaddrtrigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh9al2writeaddrtrigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh9al2writeaddrtrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh9al2writeaddrtrigFieldCh9al2writeaddrtrigShift = 0
	RegisterCh9al2writeaddrtrigFieldCh9al2writeaddrtrigMask  = 0xffffffff
)

func (r *RegisterCh9al2writeaddrtrigType) GetCh9al2writeaddrtrig() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh9al2writeaddrtrigFieldCh9al2writeaddrtrigMask) >> RegisterCh9al2writeaddrtrigFieldCh9al2writeaddrtrigShift)
}

func (r *RegisterCh9al2writeaddrtrigType) SetCh9al2writeaddrtrig(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh9al2writeaddrtrigFieldCh9al2writeaddrtrigMask)|(uint32(value)<<RegisterCh9al2writeaddrtrigFieldCh9al2writeaddrtrigShift))
}

// RegisterCh9al3ctrlType Alias for channel 9 CTRL register
type RegisterCh9al3ctrlType uint32

func (r *RegisterCh9al3ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh9al3ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh9al3ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh9al3ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh9al3ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh9al3ctrlFieldCh9al3ctrlShift = 0
	RegisterCh9al3ctrlFieldCh9al3ctrlMask  = 0xffffffff
)

func (r *RegisterCh9al3ctrlType) GetCh9al3ctrl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh9al3ctrlFieldCh9al3ctrlMask) >> RegisterCh9al3ctrlFieldCh9al3ctrlShift)
}

func (r *RegisterCh9al3ctrlType) SetCh9al3ctrl(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh9al3ctrlFieldCh9al3ctrlMask)|(uint32(value)<<RegisterCh9al3ctrlFieldCh9al3ctrlShift))
}

// RegisterCh9al3writeaddrType Alias for channel 9 WRITE_ADDR register
type RegisterCh9al3writeaddrType uint32

func (r *RegisterCh9al3writeaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh9al3writeaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh9al3writeaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh9al3writeaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh9al3writeaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh9al3writeaddrFieldCh9al3writeaddrShift = 0
	RegisterCh9al3writeaddrFieldCh9al3writeaddrMask  = 0xffffffff
)

func (r *RegisterCh9al3writeaddrType) GetCh9al3writeaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh9al3writeaddrFieldCh9al3writeaddrMask) >> RegisterCh9al3writeaddrFieldCh9al3writeaddrShift)
}

func (r *RegisterCh9al3writeaddrType) SetCh9al3writeaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh9al3writeaddrFieldCh9al3writeaddrMask)|(uint32(value)<<RegisterCh9al3writeaddrFieldCh9al3writeaddrShift))
}

// RegisterCh9al3transcountType Alias for channel 9 TRANS_COUNT register
type RegisterCh9al3transcountType uint32

func (r *RegisterCh9al3transcountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh9al3transcountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh9al3transcountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh9al3transcountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh9al3transcountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh9al3transcountFieldCh9al3transcountShift = 0
	RegisterCh9al3transcountFieldCh9al3transcountMask  = 0xffffffff
)

func (r *RegisterCh9al3transcountType) GetCh9al3transcount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh9al3transcountFieldCh9al3transcountMask) >> RegisterCh9al3transcountFieldCh9al3transcountShift)
}

func (r *RegisterCh9al3transcountType) SetCh9al3transcount(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh9al3transcountFieldCh9al3transcountMask)|(uint32(value)<<RegisterCh9al3transcountFieldCh9al3transcountShift))
}

// RegisterCh9al3readaddrtrigType Alias for channel 9 READ_ADDR register This is a trigger register (0xc). Writing a nonzero value will reload the channel counter and start the channel.
type RegisterCh9al3readaddrtrigType uint32

func (r *RegisterCh9al3readaddrtrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh9al3readaddrtrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh9al3readaddrtrigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh9al3readaddrtrigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh9al3readaddrtrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh9al3readaddrtrigFieldCh9al3readaddrtrigShift = 0
	RegisterCh9al3readaddrtrigFieldCh9al3readaddrtrigMask  = 0xffffffff
)

func (r *RegisterCh9al3readaddrtrigType) GetCh9al3readaddrtrig() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh9al3readaddrtrigFieldCh9al3readaddrtrigMask) >> RegisterCh9al3readaddrtrigFieldCh9al3readaddrtrigShift)
}

func (r *RegisterCh9al3readaddrtrigType) SetCh9al3readaddrtrig(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh9al3readaddrtrigFieldCh9al3readaddrtrigMask)|(uint32(value)<<RegisterCh9al3readaddrtrigFieldCh9al3readaddrtrigShift))
}

// RegisterCh10readaddrType DMA Channel 10 Read Address pointer
type RegisterCh10readaddrType uint32

func (r *RegisterCh10readaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh10readaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh10readaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh10readaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh10readaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh10readaddrFieldCh10readaddrShift = 0
	RegisterCh10readaddrFieldCh10readaddrMask  = 0xffffffff
)

// GetCh10readaddr This register updates automatically each time a read completes. The current value is the next address to be read by this channel.
func (r *RegisterCh10readaddrType) GetCh10readaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh10readaddrFieldCh10readaddrMask) >> RegisterCh10readaddrFieldCh10readaddrShift)
}

// SetCh10readaddr This register updates automatically each time a read completes. The current value is the next address to be read by this channel.
func (r *RegisterCh10readaddrType) SetCh10readaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh10readaddrFieldCh10readaddrMask)|(uint32(value)<<RegisterCh10readaddrFieldCh10readaddrShift))
}

// RegisterCh10writeaddrType DMA Channel 10 Write Address pointer
type RegisterCh10writeaddrType uint32

func (r *RegisterCh10writeaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh10writeaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh10writeaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh10writeaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh10writeaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh10writeaddrFieldCh10writeaddrShift = 0
	RegisterCh10writeaddrFieldCh10writeaddrMask  = 0xffffffff
)

// GetCh10writeaddr This register updates automatically each time a write completes. The current value is the next address to be written by this channel.
func (r *RegisterCh10writeaddrType) GetCh10writeaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh10writeaddrFieldCh10writeaddrMask) >> RegisterCh10writeaddrFieldCh10writeaddrShift)
}

// SetCh10writeaddr This register updates automatically each time a write completes. The current value is the next address to be written by this channel.
func (r *RegisterCh10writeaddrType) SetCh10writeaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh10writeaddrFieldCh10writeaddrMask)|(uint32(value)<<RegisterCh10writeaddrFieldCh10writeaddrShift))
}

// RegisterCh10transcountType DMA Channel 10 Transfer Count
type RegisterCh10transcountType uint32

func (r *RegisterCh10transcountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh10transcountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh10transcountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh10transcountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh10transcountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh10transcountFieldCh10transcountShift = 0
	RegisterCh10transcountFieldCh10transcountMask  = 0xffffffff
)

// GetCh10transcount Program the number of bus transfers a channel will perform before halting. Note that, if transfers are larger than one byte in size, this is not equal to the number of bytes transferred (see CTRL_DATA_SIZE). When the channel is active, reading this register shows the number of transfers remaining, updating automatically each time a write transfer completes. Writing this register sets the RELOAD value for the transfer counter. Each time this channel is triggered, the RELOAD value is copied into the live transfer counter. The channel can be started multiple times, and will perform the same number of transfers each time, as programmed by most recent write. The RELOAD value can be observed at CHx_DBG_TCR. If TRANS_COUNT is used as a trigger, the written value is used immediately as the length of the new transfer sequence, as well as being written to RELOAD.
func (r *RegisterCh10transcountType) GetCh10transcount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh10transcountFieldCh10transcountMask) >> RegisterCh10transcountFieldCh10transcountShift)
}

// SetCh10transcount Program the number of bus transfers a channel will perform before halting. Note that, if transfers are larger than one byte in size, this is not equal to the number of bytes transferred (see CTRL_DATA_SIZE). When the channel is active, reading this register shows the number of transfers remaining, updating automatically each time a write transfer completes. Writing this register sets the RELOAD value for the transfer counter. Each time this channel is triggered, the RELOAD value is copied into the live transfer counter. The channel can be started multiple times, and will perform the same number of transfers each time, as programmed by most recent write. The RELOAD value can be observed at CHx_DBG_TCR. If TRANS_COUNT is used as a trigger, the written value is used immediately as the length of the new transfer sequence, as well as being written to RELOAD.
func (r *RegisterCh10transcountType) SetCh10transcount(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh10transcountFieldCh10transcountMask)|(uint32(value)<<RegisterCh10transcountFieldCh10transcountShift))
}

// RegisterCh10ctrltrigType DMA Channel 10 Control and Status
type RegisterCh10ctrltrigType uint32

func (r *RegisterCh10ctrltrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh10ctrltrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCh10ctrltrigType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCh10ctrltrigType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)&^mask)
}

func (r *RegisterCh10ctrltrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh10ctrltrigFieldEnShift = 0
	RegisterCh10ctrltrigFieldEnMask  = 0x1
)

// GetEn DMA Channel Enable. When 1, the channel will respond to triggering events, which will cause it to become BUSY and start transferring data. When 0, the channel will ignore triggers, stop issuing transfers, and pause the current transfer sequence (i.e. BUSY will remain high if already high)
func (r *RegisterCh10ctrltrigType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh10ctrltrigFieldEnMask) != 0
}

// SetEn DMA Channel Enable. When 1, the channel will respond to triggering events, which will cause it to become BUSY and start transferring data. When 0, the channel will ignore triggers, stop issuing transfers, and pause the current transfer sequence (i.e. BUSY will remain high if already high)
func (r *RegisterCh10ctrltrigType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffe)|RegisterCh10ctrltrigFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffe)&^RegisterCh10ctrltrigFieldEnMask)
	}
}

const (
	RegisterCh10ctrltrigFieldHighpriorityShift = 1
	RegisterCh10ctrltrigFieldHighpriorityMask  = 0x2
)

// GetHighpriority HIGH_PRIORITY gives a channel preferential treatment in issue scheduling: in each scheduling round, all high priority channels are considered first, and then only a single low priority channel, before returning to the high priority channels. This only affects the order in which the DMA schedules channels. The DMA's bus priority is not changed. If the DMA is not saturated then a low priority channel will see no loss of throughput.
func (r *RegisterCh10ctrltrigType) GetHighpriority() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh10ctrltrigFieldHighpriorityMask) != 0
}

// SetHighpriority HIGH_PRIORITY gives a channel preferential treatment in issue scheduling: in each scheduling round, all high priority channels are considered first, and then only a single low priority channel, before returning to the high priority channels. This only affects the order in which the DMA schedules channels. The DMA's bus priority is not changed. If the DMA is not saturated then a low priority channel will see no loss of throughput.
func (r *RegisterCh10ctrltrigType) SetHighpriority(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffd)|RegisterCh10ctrltrigFieldHighpriorityMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffd)&^RegisterCh10ctrltrigFieldHighpriorityMask)
	}
}

type RegisterCh10ctrltrigFieldData_sizeEnumType uint8

const (
	RegisterCh10ctrltrigFieldDatasizeEnumSize_byte     RegisterCh10ctrltrigFieldData_sizeEnumType = 0x0
	RegisterCh10ctrltrigFieldDatasizeEnumSize_halfword RegisterCh10ctrltrigFieldData_sizeEnumType = 0x1
	RegisterCh10ctrltrigFieldDatasizeEnumSize_word     RegisterCh10ctrltrigFieldData_sizeEnumType = 0x2

	RegisterCh10ctrltrigFieldDatasizeShift = 2
	RegisterCh10ctrltrigFieldDatasizeMask  = 0xc
)

// GetDatasize Set the size of each bus transfer (byte/halfword/word). READ_ADDR and WRITE_ADDR advance by this amount (1/2/4 bytes) with each transfer.
func (r *RegisterCh10ctrltrigType) GetDatasize() RegisterCh10ctrltrigFieldData_sizeEnumType {
	return RegisterCh10ctrltrigFieldData_sizeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh10ctrltrigFieldDatasizeMask) >> RegisterCh10ctrltrigFieldDatasizeShift)
}

// SetDatasize Set the size of each bus transfer (byte/halfword/word). READ_ADDR and WRITE_ADDR advance by this amount (1/2/4 bytes) with each transfer.
func (r *RegisterCh10ctrltrigType) SetDatasize(value RegisterCh10ctrltrigFieldData_sizeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffff3)|(uint32(value)<<RegisterCh10ctrltrigFieldDatasizeShift))
}

const (
	RegisterCh10ctrltrigFieldIncrreadShift = 4
	RegisterCh10ctrltrigFieldIncrreadMask  = 0x10
)

// GetIncrread If 1, the read address increments with each transfer. If 0, each read is directed to the same, initial address. Generally this should be disabled for peripheral-to-memory transfers.
func (r *RegisterCh10ctrltrigType) GetIncrread() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh10ctrltrigFieldIncrreadMask) != 0
}

// SetIncrread If 1, the read address increments with each transfer. If 0, each read is directed to the same, initial address. Generally this should be disabled for peripheral-to-memory transfers.
func (r *RegisterCh10ctrltrigType) SetIncrread(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffef)|RegisterCh10ctrltrigFieldIncrreadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffef)&^RegisterCh10ctrltrigFieldIncrreadMask)
	}
}

const (
	RegisterCh10ctrltrigFieldIncrwriteShift = 5
	RegisterCh10ctrltrigFieldIncrwriteMask  = 0x20
)

// GetIncrwrite If 1, the write address increments with each transfer. If 0, each write is directed to the same, initial address. Generally this should be disabled for memory-to-peripheral transfers.
func (r *RegisterCh10ctrltrigType) GetIncrwrite() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh10ctrltrigFieldIncrwriteMask) != 0
}

// SetIncrwrite If 1, the write address increments with each transfer. If 0, each write is directed to the same, initial address. Generally this should be disabled for memory-to-peripheral transfers.
func (r *RegisterCh10ctrltrigType) SetIncrwrite(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffdf)|RegisterCh10ctrltrigFieldIncrwriteMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffdf)&^RegisterCh10ctrltrigFieldIncrwriteMask)
	}
}

type RegisterCh10ctrltrigFieldRing_sizeEnumType uint8

const (
	RegisterCh10ctrltrigFieldRingsizeEnumRing_none RegisterCh10ctrltrigFieldRing_sizeEnumType = 0x0

	RegisterCh10ctrltrigFieldRingsizeShift = 6
	RegisterCh10ctrltrigFieldRingsizeMask  = 0x3c0
)

// GetRingsize Size of address wrap region. If 0, don't wrap. For values n > 0, only the lower n bits of the address will change. This wraps the address on a (1 << n) byte boundary, facilitating access to naturally-aligned ring buffers. Ring sizes between 2 and 32768 bytes are possible. This can apply to either read or write addresses, based on value of RING_SEL.
func (r *RegisterCh10ctrltrigType) GetRingsize() RegisterCh10ctrltrigFieldRing_sizeEnumType {
	return RegisterCh10ctrltrigFieldRing_sizeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh10ctrltrigFieldRingsizeMask) >> RegisterCh10ctrltrigFieldRingsizeShift)
}

// SetRingsize Size of address wrap region. If 0, don't wrap. For values n > 0, only the lower n bits of the address will change. This wraps the address on a (1 << n) byte boundary, facilitating access to naturally-aligned ring buffers. Ring sizes between 2 and 32768 bytes are possible. This can apply to either read or write addresses, based on value of RING_SEL.
func (r *RegisterCh10ctrltrigType) SetRingsize(value RegisterCh10ctrltrigFieldRing_sizeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffc3f)|(uint32(value)<<RegisterCh10ctrltrigFieldRingsizeShift))
}

const (
	RegisterCh10ctrltrigFieldRingselShift = 10
	RegisterCh10ctrltrigFieldRingselMask  = 0x400
)

// GetRingsel Select whether RING_SIZE applies to read or write addresses. If 0, read addresses are wrapped on a (1 << RING_SIZE) boundary. If 1, write addresses are wrapped.
func (r *RegisterCh10ctrltrigType) GetRingsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh10ctrltrigFieldRingselMask) != 0
}

// SetRingsel Select whether RING_SIZE applies to read or write addresses. If 0, read addresses are wrapped on a (1 << RING_SIZE) boundary. If 1, write addresses are wrapped.
func (r *RegisterCh10ctrltrigType) SetRingsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffbff)|RegisterCh10ctrltrigFieldRingselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffbff)&^RegisterCh10ctrltrigFieldRingselMask)
	}
}

const (
	RegisterCh10ctrltrigFieldChaintoShift = 11
	RegisterCh10ctrltrigFieldChaintoMask  = 0x7800
)

// GetChainto When this channel completes, it will trigger the channel indicated by CHAIN_TO. Disable by setting CHAIN_TO = _(this channel)_.
func (r *RegisterCh10ctrltrigType) GetChainto() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh10ctrltrigFieldChaintoMask) >> RegisterCh10ctrltrigFieldChaintoShift)
}

// SetChainto When this channel completes, it will trigger the channel indicated by CHAIN_TO. Disable by setting CHAIN_TO = _(this channel)_.
func (r *RegisterCh10ctrltrigType) SetChainto(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xff87ff)|(uint32(value)<<RegisterCh10ctrltrigFieldChaintoShift))
}

type RegisterCh10ctrltrigFieldTreq_selEnumType uint8

const (
	// RegisterCh10ctrltrigFieldTreqselEnumPio0_tx0 Select PIO0's TX FIFO 0 as TREQ
	RegisterCh10ctrltrigFieldTreqselEnumPio0_tx0 RegisterCh10ctrltrigFieldTreq_selEnumType = 0x0

	// RegisterCh10ctrltrigFieldTreqselEnumPio0_tx1 Select PIO0's TX FIFO 1 as TREQ
	RegisterCh10ctrltrigFieldTreqselEnumPio0_tx1 RegisterCh10ctrltrigFieldTreq_selEnumType = 0x1

	// RegisterCh10ctrltrigFieldTreqselEnumPio0_tx2 Select PIO0's TX FIFO 2 as TREQ
	RegisterCh10ctrltrigFieldTreqselEnumPio0_tx2 RegisterCh10ctrltrigFieldTreq_selEnumType = 0x2

	// RegisterCh10ctrltrigFieldTreqselEnumPio0_tx3 Select PIO0's TX FIFO 3 as TREQ
	RegisterCh10ctrltrigFieldTreqselEnumPio0_tx3 RegisterCh10ctrltrigFieldTreq_selEnumType = 0x3

	// RegisterCh10ctrltrigFieldTreqselEnumPio0_rx0 Select PIO0's RX FIFO 0 as TREQ
	RegisterCh10ctrltrigFieldTreqselEnumPio0_rx0 RegisterCh10ctrltrigFieldTreq_selEnumType = 0x4

	// RegisterCh10ctrltrigFieldTreqselEnumPio0_rx1 Select PIO0's RX FIFO 1 as TREQ
	RegisterCh10ctrltrigFieldTreqselEnumPio0_rx1 RegisterCh10ctrltrigFieldTreq_selEnumType = 0x5

	// RegisterCh10ctrltrigFieldTreqselEnumPio0_rx2 Select PIO0's RX FIFO 2 as TREQ
	RegisterCh10ctrltrigFieldTreqselEnumPio0_rx2 RegisterCh10ctrltrigFieldTreq_selEnumType = 0x6

	// RegisterCh10ctrltrigFieldTreqselEnumPio0_rx3 Select PIO0's RX FIFO 3 as TREQ
	RegisterCh10ctrltrigFieldTreqselEnumPio0_rx3 RegisterCh10ctrltrigFieldTreq_selEnumType = 0x7

	// RegisterCh10ctrltrigFieldTreqselEnumPio1_tx0 Select PIO1's TX FIFO 0 as TREQ
	RegisterCh10ctrltrigFieldTreqselEnumPio1_tx0 RegisterCh10ctrltrigFieldTreq_selEnumType = 0x8

	// RegisterCh10ctrltrigFieldTreqselEnumPio1_tx1 Select PIO1's TX FIFO 1 as TREQ
	RegisterCh10ctrltrigFieldTreqselEnumPio1_tx1 RegisterCh10ctrltrigFieldTreq_selEnumType = 0x9

	// RegisterCh10ctrltrigFieldTreqselEnumPio1_tx2 Select PIO1's TX FIFO 2 as TREQ
	RegisterCh10ctrltrigFieldTreqselEnumPio1_tx2 RegisterCh10ctrltrigFieldTreq_selEnumType = 0xa

	// RegisterCh10ctrltrigFieldTreqselEnumPio1_tx3 Select PIO1's TX FIFO 3 as TREQ
	RegisterCh10ctrltrigFieldTreqselEnumPio1_tx3 RegisterCh10ctrltrigFieldTreq_selEnumType = 0xb

	// RegisterCh10ctrltrigFieldTreqselEnumPio1_rx0 Select PIO1's RX FIFO 0 as TREQ
	RegisterCh10ctrltrigFieldTreqselEnumPio1_rx0 RegisterCh10ctrltrigFieldTreq_selEnumType = 0xc

	// RegisterCh10ctrltrigFieldTreqselEnumPio1_rx1 Select PIO1's RX FIFO 1 as TREQ
	RegisterCh10ctrltrigFieldTreqselEnumPio1_rx1 RegisterCh10ctrltrigFieldTreq_selEnumType = 0xd

	// RegisterCh10ctrltrigFieldTreqselEnumPio1_rx2 Select PIO1's RX FIFO 2 as TREQ
	RegisterCh10ctrltrigFieldTreqselEnumPio1_rx2 RegisterCh10ctrltrigFieldTreq_selEnumType = 0xe

	// RegisterCh10ctrltrigFieldTreqselEnumPio1_rx3 Select PIO1's RX FIFO 3 as TREQ
	RegisterCh10ctrltrigFieldTreqselEnumPio1_rx3 RegisterCh10ctrltrigFieldTreq_selEnumType = 0xf

	// RegisterCh10ctrltrigFieldTreqselEnumSpi0_tx Select SPI0's TX FIFO as TREQ
	RegisterCh10ctrltrigFieldTreqselEnumSpi0_tx RegisterCh10ctrltrigFieldTreq_selEnumType = 0x10

	// RegisterCh10ctrltrigFieldTreqselEnumSpi0_rx Select SPI0's RX FIFO as TREQ
	RegisterCh10ctrltrigFieldTreqselEnumSpi0_rx RegisterCh10ctrltrigFieldTreq_selEnumType = 0x11

	// RegisterCh10ctrltrigFieldTreqselEnumSpi1_tx Select SPI1's TX FIFO as TREQ
	RegisterCh10ctrltrigFieldTreqselEnumSpi1_tx RegisterCh10ctrltrigFieldTreq_selEnumType = 0x12

	// RegisterCh10ctrltrigFieldTreqselEnumSpi1_rx Select SPI1's RX FIFO as TREQ
	RegisterCh10ctrltrigFieldTreqselEnumSpi1_rx RegisterCh10ctrltrigFieldTreq_selEnumType = 0x13

	// RegisterCh10ctrltrigFieldTreqselEnumUart0_tx Select UART0's TX FIFO as TREQ
	RegisterCh10ctrltrigFieldTreqselEnumUart0_tx RegisterCh10ctrltrigFieldTreq_selEnumType = 0x14

	// RegisterCh10ctrltrigFieldTreqselEnumUart0_rx Select UART0's RX FIFO as TREQ
	RegisterCh10ctrltrigFieldTreqselEnumUart0_rx RegisterCh10ctrltrigFieldTreq_selEnumType = 0x15

	// RegisterCh10ctrltrigFieldTreqselEnumUart1_tx Select UART1's TX FIFO as TREQ
	RegisterCh10ctrltrigFieldTreqselEnumUart1_tx RegisterCh10ctrltrigFieldTreq_selEnumType = 0x16

	// RegisterCh10ctrltrigFieldTreqselEnumUart1_rx Select UART1's RX FIFO as TREQ
	RegisterCh10ctrltrigFieldTreqselEnumUart1_rx RegisterCh10ctrltrigFieldTreq_selEnumType = 0x17

	// RegisterCh10ctrltrigFieldTreqselEnumPwm_wrap0 Select PWM Counter 0's Wrap Value as TREQ
	RegisterCh10ctrltrigFieldTreqselEnumPwm_wrap0 RegisterCh10ctrltrigFieldTreq_selEnumType = 0x18

	// RegisterCh10ctrltrigFieldTreqselEnumPwm_wrap1 Select PWM Counter 1's Wrap Value as TREQ
	RegisterCh10ctrltrigFieldTreqselEnumPwm_wrap1 RegisterCh10ctrltrigFieldTreq_selEnumType = 0x19

	// RegisterCh10ctrltrigFieldTreqselEnumPwm_wrap2 Select PWM Counter 2's Wrap Value as TREQ
	RegisterCh10ctrltrigFieldTreqselEnumPwm_wrap2 RegisterCh10ctrltrigFieldTreq_selEnumType = 0x1a

	// RegisterCh10ctrltrigFieldTreqselEnumPwm_wrap3 Select PWM Counter 3's Wrap Value as TREQ
	RegisterCh10ctrltrigFieldTreqselEnumPwm_wrap3 RegisterCh10ctrltrigFieldTreq_selEnumType = 0x1b

	// RegisterCh10ctrltrigFieldTreqselEnumPwm_wrap4 Select PWM Counter 4's Wrap Value as TREQ
	RegisterCh10ctrltrigFieldTreqselEnumPwm_wrap4 RegisterCh10ctrltrigFieldTreq_selEnumType = 0x1c

	// RegisterCh10ctrltrigFieldTreqselEnumPwm_wrap5 Select PWM Counter 5's Wrap Value as TREQ
	RegisterCh10ctrltrigFieldTreqselEnumPwm_wrap5 RegisterCh10ctrltrigFieldTreq_selEnumType = 0x1d

	// RegisterCh10ctrltrigFieldTreqselEnumPwm_wrap6 Select PWM Counter 6's Wrap Value as TREQ
	RegisterCh10ctrltrigFieldTreqselEnumPwm_wrap6 RegisterCh10ctrltrigFieldTreq_selEnumType = 0x1e

	// RegisterCh10ctrltrigFieldTreqselEnumPwm_wrap7 Select PWM Counter 7's Wrap Value as TREQ
	RegisterCh10ctrltrigFieldTreqselEnumPwm_wrap7 RegisterCh10ctrltrigFieldTreq_selEnumType = 0x1f

	// RegisterCh10ctrltrigFieldTreqselEnumI2c0_tx Select I2C0's TX FIFO as TREQ
	RegisterCh10ctrltrigFieldTreqselEnumI2c0_tx RegisterCh10ctrltrigFieldTreq_selEnumType = 0x20

	// RegisterCh10ctrltrigFieldTreqselEnumI2c0_rx Select I2C0's RX FIFO as TREQ
	RegisterCh10ctrltrigFieldTreqselEnumI2c0_rx RegisterCh10ctrltrigFieldTreq_selEnumType = 0x21

	// RegisterCh10ctrltrigFieldTreqselEnumI2c1_tx Select I2C1's TX FIFO as TREQ
	RegisterCh10ctrltrigFieldTreqselEnumI2c1_tx RegisterCh10ctrltrigFieldTreq_selEnumType = 0x22

	// RegisterCh10ctrltrigFieldTreqselEnumI2c1_rx Select I2C1's RX FIFO as TREQ
	RegisterCh10ctrltrigFieldTreqselEnumI2c1_rx RegisterCh10ctrltrigFieldTreq_selEnumType = 0x23

	// RegisterCh10ctrltrigFieldTreqselEnumAdc Select the ADC as TREQ
	RegisterCh10ctrltrigFieldTreqselEnumAdc RegisterCh10ctrltrigFieldTreq_selEnumType = 0x24

	// RegisterCh10ctrltrigFieldTreqselEnumXip_stream Select the XIP Streaming FIFO as TREQ
	RegisterCh10ctrltrigFieldTreqselEnumXip_stream RegisterCh10ctrltrigFieldTreq_selEnumType = 0x25

	// RegisterCh10ctrltrigFieldTreqselEnumXip_ssitx Select the XIP SSI TX FIFO as TREQ
	RegisterCh10ctrltrigFieldTreqselEnumXip_ssitx RegisterCh10ctrltrigFieldTreq_selEnumType = 0x26

	// RegisterCh10ctrltrigFieldTreqselEnumXip_ssirx Select the XIP SSI RX FIFO as TREQ
	RegisterCh10ctrltrigFieldTreqselEnumXip_ssirx RegisterCh10ctrltrigFieldTreq_selEnumType = 0x27

	// RegisterCh10ctrltrigFieldTreqselEnumTimer0 Select Timer 0 as TREQ
	RegisterCh10ctrltrigFieldTreqselEnumTimer0 RegisterCh10ctrltrigFieldTreq_selEnumType = 0x3b

	// RegisterCh10ctrltrigFieldTreqselEnumTimer1 Select Timer 1 as TREQ
	RegisterCh10ctrltrigFieldTreqselEnumTimer1 RegisterCh10ctrltrigFieldTreq_selEnumType = 0x3c

	// RegisterCh10ctrltrigFieldTreqselEnumTimer2 Select Timer 2 as TREQ (Optional)
	RegisterCh10ctrltrigFieldTreqselEnumTimer2 RegisterCh10ctrltrigFieldTreq_selEnumType = 0x3d

	// RegisterCh10ctrltrigFieldTreqselEnumTimer3 Select Timer 3 as TREQ (Optional)
	RegisterCh10ctrltrigFieldTreqselEnumTimer3 RegisterCh10ctrltrigFieldTreq_selEnumType = 0x3e

	// RegisterCh10ctrltrigFieldTreqselEnumPermanent Permanent request, for unpaced transfers.
	RegisterCh10ctrltrigFieldTreqselEnumPermanent RegisterCh10ctrltrigFieldTreq_selEnumType = 0x3f

	RegisterCh10ctrltrigFieldTreqselShift = 15
	RegisterCh10ctrltrigFieldTreqselMask  = 0x1f8000
)

// GetTreqsel Select a Transfer Request signal. The channel uses the transfer request signal to pace its data transfer rate. Sources for TREQ signals are internal (TIMERS) or external (DREQ, a Data Request from the system). 0x0 to 0x3a -> select DREQ n as TREQ
func (r *RegisterCh10ctrltrigType) GetTreqsel() RegisterCh10ctrltrigFieldTreq_selEnumType {
	return RegisterCh10ctrltrigFieldTreq_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh10ctrltrigFieldTreqselMask) >> RegisterCh10ctrltrigFieldTreqselShift)
}

// SetTreqsel Select a Transfer Request signal. The channel uses the transfer request signal to pace its data transfer rate. Sources for TREQ signals are internal (TIMERS) or external (DREQ, a Data Request from the system). 0x0 to 0x3a -> select DREQ n as TREQ
func (r *RegisterCh10ctrltrigType) SetTreqsel(value RegisterCh10ctrltrigFieldTreq_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xe07fff)|(uint32(value)<<RegisterCh10ctrltrigFieldTreqselShift))
}

const (
	RegisterCh10ctrltrigFieldIrqquietShift = 21
	RegisterCh10ctrltrigFieldIrqquietMask  = 0x200000
)

// GetIrqquiet In QUIET mode, the channel does not generate IRQs at the end of every transfer block. Instead, an IRQ is raised when NULL is written to a trigger register, indicating the end of a control block chain. This reduces the number of interrupts to be serviced by the CPU when transferring a DMA chain of many small control blocks.
func (r *RegisterCh10ctrltrigType) GetIrqquiet() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh10ctrltrigFieldIrqquietMask) != 0
}

// SetIrqquiet In QUIET mode, the channel does not generate IRQs at the end of every transfer block. Instead, an IRQ is raised when NULL is written to a trigger register, indicating the end of a control block chain. This reduces the number of interrupts to be serviced by the CPU when transferring a DMA chain of many small control blocks.
func (r *RegisterCh10ctrltrigType) SetIrqquiet(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdfffff)|RegisterCh10ctrltrigFieldIrqquietMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdfffff)&^RegisterCh10ctrltrigFieldIrqquietMask)
	}
}

const (
	RegisterCh10ctrltrigFieldBswapShift = 22
	RegisterCh10ctrltrigFieldBswapMask  = 0x400000
)

// GetBswap Apply byte-swap transformation to DMA data. For byte data, this has no effect. For halfword data, the two bytes of each halfword are swapped. For word data, the four bytes of each word are swapped to reverse order.
func (r *RegisterCh10ctrltrigType) GetBswap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh10ctrltrigFieldBswapMask) != 0
}

// SetBswap Apply byte-swap transformation to DMA data. For byte data, this has no effect. For halfword data, the two bytes of each halfword are swapped. For word data, the four bytes of each word are swapped to reverse order.
func (r *RegisterCh10ctrltrigType) SetBswap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbfffff)|RegisterCh10ctrltrigFieldBswapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbfffff)&^RegisterCh10ctrltrigFieldBswapMask)
	}
}

const (
	RegisterCh10ctrltrigFieldSniffenShift = 23
	RegisterCh10ctrltrigFieldSniffenMask  = 0x800000
)

// GetSniffen If 1, this channel's data transfers are visible to the sniff hardware, and each transfer will advance the state of the checksum. This only applies if the sniff hardware is enabled, and has this channel selected. This allows checksum to be enabled or disabled on a per-control- block basis.
func (r *RegisterCh10ctrltrigType) GetSniffen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh10ctrltrigFieldSniffenMask) != 0
}

// SetSniffen If 1, this channel's data transfers are visible to the sniff hardware, and each transfer will advance the state of the checksum. This only applies if the sniff hardware is enabled, and has this channel selected. This allows checksum to be enabled or disabled on a per-control- block basis.
func (r *RegisterCh10ctrltrigType) SetSniffen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fffff)|RegisterCh10ctrltrigFieldSniffenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fffff)&^RegisterCh10ctrltrigFieldSniffenMask)
	}
}

const (
	RegisterCh10ctrltrigFieldBusyShift = 24
	RegisterCh10ctrltrigFieldBusyMask  = 0x1000000
)

// GetBusy This flag goes high when the channel starts a new transfer sequence, and low when the last transfer of that sequence completes. Clearing EN while BUSY is high pauses the channel, and BUSY will stay high while paused. To terminate a sequence early (and clear the BUSY flag), see CHAN_ABORT.
func (r *RegisterCh10ctrltrigType) GetBusy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh10ctrltrigFieldBusyMask) != 0
}

const (
	RegisterCh10ctrltrigFieldWriteerrorShift = 29
	RegisterCh10ctrltrigFieldWriteerrorMask  = 0x20000000
)

// GetWriteerror If 1, the channel received a write bus error. Write one to clear. WRITE_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 5 transfers later)
func (r *RegisterCh10ctrltrigType) GetWriteerror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh10ctrltrigFieldWriteerrorMask) != 0
}

// ClearWriteerror If 1, the channel received a write bus error. Write one to clear. WRITE_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 5 transfers later)
//
// ClearWriteerror clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCh10ctrltrigType) ClearWriteerror() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)|RegisterCh10ctrltrigFieldWriteerrorMask)
}

const (
	RegisterCh10ctrltrigFieldReaderrorShift = 30
	RegisterCh10ctrltrigFieldReaderrorMask  = 0x40000000
)

// GetReaderror If 1, the channel received a read bus error. Write one to clear. READ_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 3 transfers later)
func (r *RegisterCh10ctrltrigType) GetReaderror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh10ctrltrigFieldReaderrorMask) != 0
}

// ClearReaderror If 1, the channel received a read bus error. Write one to clear. READ_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 3 transfers later)
//
// ClearReaderror clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCh10ctrltrigType) ClearReaderror() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)|RegisterCh10ctrltrigFieldReaderrorMask)
}

const (
	RegisterCh10ctrltrigFieldAhberrorShift = 31
	RegisterCh10ctrltrigFieldAhberrorMask  = 0x80000000
)

// GetAhberror Logical OR of the READ_ERROR and WRITE_ERROR flags. The channel halts when it encounters any bus error, and always raises its channel IRQ flag.
func (r *RegisterCh10ctrltrigType) GetAhberror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh10ctrltrigFieldAhberrorMask) != 0
}

// RegisterCh10al1ctrlType Alias for channel 10 CTRL register
type RegisterCh10al1ctrlType uint32

func (r *RegisterCh10al1ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh10al1ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh10al1ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh10al1ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh10al1ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh10al1ctrlFieldCh10al1ctrlShift = 0
	RegisterCh10al1ctrlFieldCh10al1ctrlMask  = 0xffffffff
)

func (r *RegisterCh10al1ctrlType) GetCh10al1ctrl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh10al1ctrlFieldCh10al1ctrlMask) >> RegisterCh10al1ctrlFieldCh10al1ctrlShift)
}

func (r *RegisterCh10al1ctrlType) SetCh10al1ctrl(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh10al1ctrlFieldCh10al1ctrlMask)|(uint32(value)<<RegisterCh10al1ctrlFieldCh10al1ctrlShift))
}

// RegisterCh10al1readaddrType Alias for channel 10 READ_ADDR register
type RegisterCh10al1readaddrType uint32

func (r *RegisterCh10al1readaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh10al1readaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh10al1readaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh10al1readaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh10al1readaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh10al1readaddrFieldCh10al1readaddrShift = 0
	RegisterCh10al1readaddrFieldCh10al1readaddrMask  = 0xffffffff
)

func (r *RegisterCh10al1readaddrType) GetCh10al1readaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh10al1readaddrFieldCh10al1readaddrMask) >> RegisterCh10al1readaddrFieldCh10al1readaddrShift)
}

func (r *RegisterCh10al1readaddrType) SetCh10al1readaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh10al1readaddrFieldCh10al1readaddrMask)|(uint32(value)<<RegisterCh10al1readaddrFieldCh10al1readaddrShift))
}

// RegisterCh10al1writeaddrType Alias for channel 10 WRITE_ADDR register
type RegisterCh10al1writeaddrType uint32

func (r *RegisterCh10al1writeaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh10al1writeaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh10al1writeaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh10al1writeaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh10al1writeaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh10al1writeaddrFieldCh10al1writeaddrShift = 0
	RegisterCh10al1writeaddrFieldCh10al1writeaddrMask  = 0xffffffff
)

func (r *RegisterCh10al1writeaddrType) GetCh10al1writeaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh10al1writeaddrFieldCh10al1writeaddrMask) >> RegisterCh10al1writeaddrFieldCh10al1writeaddrShift)
}

func (r *RegisterCh10al1writeaddrType) SetCh10al1writeaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh10al1writeaddrFieldCh10al1writeaddrMask)|(uint32(value)<<RegisterCh10al1writeaddrFieldCh10al1writeaddrShift))
}

// RegisterCh10al1transcounttrigType Alias for channel 10 TRANS_COUNT register This is a trigger register (0xc). Writing a nonzero value will reload the channel counter and start the channel.
type RegisterCh10al1transcounttrigType uint32

func (r *RegisterCh10al1transcounttrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh10al1transcounttrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh10al1transcounttrigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh10al1transcounttrigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh10al1transcounttrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh10al1transcounttrigFieldCh10al1transcounttrigShift = 0
	RegisterCh10al1transcounttrigFieldCh10al1transcounttrigMask  = 0xffffffff
)

func (r *RegisterCh10al1transcounttrigType) GetCh10al1transcounttrig() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh10al1transcounttrigFieldCh10al1transcounttrigMask) >> RegisterCh10al1transcounttrigFieldCh10al1transcounttrigShift)
}

func (r *RegisterCh10al1transcounttrigType) SetCh10al1transcounttrig(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh10al1transcounttrigFieldCh10al1transcounttrigMask)|(uint32(value)<<RegisterCh10al1transcounttrigFieldCh10al1transcounttrigShift))
}

// RegisterCh10al2ctrlType Alias for channel 10 CTRL register
type RegisterCh10al2ctrlType uint32

func (r *RegisterCh10al2ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh10al2ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh10al2ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh10al2ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh10al2ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh10al2ctrlFieldCh10al2ctrlShift = 0
	RegisterCh10al2ctrlFieldCh10al2ctrlMask  = 0xffffffff
)

func (r *RegisterCh10al2ctrlType) GetCh10al2ctrl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh10al2ctrlFieldCh10al2ctrlMask) >> RegisterCh10al2ctrlFieldCh10al2ctrlShift)
}

func (r *RegisterCh10al2ctrlType) SetCh10al2ctrl(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh10al2ctrlFieldCh10al2ctrlMask)|(uint32(value)<<RegisterCh10al2ctrlFieldCh10al2ctrlShift))
}

// RegisterCh10al2transcountType Alias for channel 10 TRANS_COUNT register
type RegisterCh10al2transcountType uint32

func (r *RegisterCh10al2transcountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh10al2transcountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh10al2transcountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh10al2transcountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh10al2transcountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh10al2transcountFieldCh10al2transcountShift = 0
	RegisterCh10al2transcountFieldCh10al2transcountMask  = 0xffffffff
)

func (r *RegisterCh10al2transcountType) GetCh10al2transcount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh10al2transcountFieldCh10al2transcountMask) >> RegisterCh10al2transcountFieldCh10al2transcountShift)
}

func (r *RegisterCh10al2transcountType) SetCh10al2transcount(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh10al2transcountFieldCh10al2transcountMask)|(uint32(value)<<RegisterCh10al2transcountFieldCh10al2transcountShift))
}

// RegisterCh10al2readaddrType Alias for channel 10 READ_ADDR register
type RegisterCh10al2readaddrType uint32

func (r *RegisterCh10al2readaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh10al2readaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh10al2readaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh10al2readaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh10al2readaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh10al2readaddrFieldCh10al2readaddrShift = 0
	RegisterCh10al2readaddrFieldCh10al2readaddrMask  = 0xffffffff
)

func (r *RegisterCh10al2readaddrType) GetCh10al2readaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh10al2readaddrFieldCh10al2readaddrMask) >> RegisterCh10al2readaddrFieldCh10al2readaddrShift)
}

func (r *RegisterCh10al2readaddrType) SetCh10al2readaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh10al2readaddrFieldCh10al2readaddrMask)|(uint32(value)<<RegisterCh10al2readaddrFieldCh10al2readaddrShift))
}

// RegisterCh10al2writeaddrtrigType Alias for channel 10 WRITE_ADDR register This is a trigger register (0xc). Writing a nonzero value will reload the channel counter and start the channel.
type RegisterCh10al2writeaddrtrigType uint32

func (r *RegisterCh10al2writeaddrtrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh10al2writeaddrtrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh10al2writeaddrtrigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh10al2writeaddrtrigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh10al2writeaddrtrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh10al2writeaddrtrigFieldCh10al2writeaddrtrigShift = 0
	RegisterCh10al2writeaddrtrigFieldCh10al2writeaddrtrigMask  = 0xffffffff
)

func (r *RegisterCh10al2writeaddrtrigType) GetCh10al2writeaddrtrig() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh10al2writeaddrtrigFieldCh10al2writeaddrtrigMask) >> RegisterCh10al2writeaddrtrigFieldCh10al2writeaddrtrigShift)
}

func (r *RegisterCh10al2writeaddrtrigType) SetCh10al2writeaddrtrig(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh10al2writeaddrtrigFieldCh10al2writeaddrtrigMask)|(uint32(value)<<RegisterCh10al2writeaddrtrigFieldCh10al2writeaddrtrigShift))
}

// RegisterCh10al3ctrlType Alias for channel 10 CTRL register
type RegisterCh10al3ctrlType uint32

func (r *RegisterCh10al3ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh10al3ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh10al3ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh10al3ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh10al3ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh10al3ctrlFieldCh10al3ctrlShift = 0
	RegisterCh10al3ctrlFieldCh10al3ctrlMask  = 0xffffffff
)

func (r *RegisterCh10al3ctrlType) GetCh10al3ctrl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh10al3ctrlFieldCh10al3ctrlMask) >> RegisterCh10al3ctrlFieldCh10al3ctrlShift)
}

func (r *RegisterCh10al3ctrlType) SetCh10al3ctrl(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh10al3ctrlFieldCh10al3ctrlMask)|(uint32(value)<<RegisterCh10al3ctrlFieldCh10al3ctrlShift))
}

// RegisterCh10al3writeaddrType Alias for channel 10 WRITE_ADDR register
type RegisterCh10al3writeaddrType uint32

func (r *RegisterCh10al3writeaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh10al3writeaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh10al3writeaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh10al3writeaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh10al3writeaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh10al3writeaddrFieldCh10al3writeaddrShift = 0
	RegisterCh10al3writeaddrFieldCh10al3writeaddrMask  = 0xffffffff
)

func (r *RegisterCh10al3writeaddrType) GetCh10al3writeaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh10al3writeaddrFieldCh10al3writeaddrMask) >> RegisterCh10al3writeaddrFieldCh10al3writeaddrShift)
}

func (r *RegisterCh10al3writeaddrType) SetCh10al3writeaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh10al3writeaddrFieldCh10al3writeaddrMask)|(uint32(value)<<RegisterCh10al3writeaddrFieldCh10al3writeaddrShift))
}

// RegisterCh10al3transcountType Alias for channel 10 TRANS_COUNT register
type RegisterCh10al3transcountType uint32

func (r *RegisterCh10al3transcountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh10al3transcountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh10al3transcountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh10al3transcountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh10al3transcountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh10al3transcountFieldCh10al3transcountShift = 0
	RegisterCh10al3transcountFieldCh10al3transcountMask  = 0xffffffff
)

func (r *RegisterCh10al3transcountType) GetCh10al3transcount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh10al3transcountFieldCh10al3transcountMask) >> RegisterCh10al3transcountFieldCh10al3transcountShift)
}

func (r *RegisterCh10al3transcountType) SetCh10al3transcount(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh10al3transcountFieldCh10al3transcountMask)|(uint32(value)<<RegisterCh10al3transcountFieldCh10al3transcountShift))
}

// RegisterCh10al3readaddrtrigType Alias for channel 10 READ_ADDR register This is a trigger register (0xc). Writing a nonzero value will reload the channel counter and start the channel.
type RegisterCh10al3readaddrtrigType uint32

func (r *RegisterCh10al3readaddrtrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh10al3readaddrtrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh10al3readaddrtrigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh10al3readaddrtrigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh10al3readaddrtrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh10al3readaddrtrigFieldCh10al3readaddrtrigShift = 0
	RegisterCh10al3readaddrtrigFieldCh10al3readaddrtrigMask  = 0xffffffff
)

func (r *RegisterCh10al3readaddrtrigType) GetCh10al3readaddrtrig() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh10al3readaddrtrigFieldCh10al3readaddrtrigMask) >> RegisterCh10al3readaddrtrigFieldCh10al3readaddrtrigShift)
}

func (r *RegisterCh10al3readaddrtrigType) SetCh10al3readaddrtrig(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh10al3readaddrtrigFieldCh10al3readaddrtrigMask)|(uint32(value)<<RegisterCh10al3readaddrtrigFieldCh10al3readaddrtrigShift))
}

// RegisterCh11readaddrType DMA Channel 11 Read Address pointer
type RegisterCh11readaddrType uint32

func (r *RegisterCh11readaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh11readaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh11readaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh11readaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh11readaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh11readaddrFieldCh11readaddrShift = 0
	RegisterCh11readaddrFieldCh11readaddrMask  = 0xffffffff
)

// GetCh11readaddr This register updates automatically each time a read completes. The current value is the next address to be read by this channel.
func (r *RegisterCh11readaddrType) GetCh11readaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh11readaddrFieldCh11readaddrMask) >> RegisterCh11readaddrFieldCh11readaddrShift)
}

// SetCh11readaddr This register updates automatically each time a read completes. The current value is the next address to be read by this channel.
func (r *RegisterCh11readaddrType) SetCh11readaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh11readaddrFieldCh11readaddrMask)|(uint32(value)<<RegisterCh11readaddrFieldCh11readaddrShift))
}

// RegisterCh11writeaddrType DMA Channel 11 Write Address pointer
type RegisterCh11writeaddrType uint32

func (r *RegisterCh11writeaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh11writeaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh11writeaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh11writeaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh11writeaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh11writeaddrFieldCh11writeaddrShift = 0
	RegisterCh11writeaddrFieldCh11writeaddrMask  = 0xffffffff
)

// GetCh11writeaddr This register updates automatically each time a write completes. The current value is the next address to be written by this channel.
func (r *RegisterCh11writeaddrType) GetCh11writeaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh11writeaddrFieldCh11writeaddrMask) >> RegisterCh11writeaddrFieldCh11writeaddrShift)
}

// SetCh11writeaddr This register updates automatically each time a write completes. The current value is the next address to be written by this channel.
func (r *RegisterCh11writeaddrType) SetCh11writeaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh11writeaddrFieldCh11writeaddrMask)|(uint32(value)<<RegisterCh11writeaddrFieldCh11writeaddrShift))
}

// RegisterCh11transcountType DMA Channel 11 Transfer Count
type RegisterCh11transcountType uint32

func (r *RegisterCh11transcountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh11transcountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh11transcountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh11transcountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh11transcountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh11transcountFieldCh11transcountShift = 0
	RegisterCh11transcountFieldCh11transcountMask  = 0xffffffff
)

// GetCh11transcount Program the number of bus transfers a channel will perform before halting. Note that, if transfers are larger than one byte in size, this is not equal to the number of bytes transferred (see CTRL_DATA_SIZE). When the channel is active, reading this register shows the number of transfers remaining, updating automatically each time a write transfer completes. Writing this register sets the RELOAD value for the transfer counter. Each time this channel is triggered, the RELOAD value is copied into the live transfer counter. The channel can be started multiple times, and will perform the same number of transfers each time, as programmed by most recent write. The RELOAD value can be observed at CHx_DBG_TCR. If TRANS_COUNT is used as a trigger, the written value is used immediately as the length of the new transfer sequence, as well as being written to RELOAD.
func (r *RegisterCh11transcountType) GetCh11transcount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh11transcountFieldCh11transcountMask) >> RegisterCh11transcountFieldCh11transcountShift)
}

// SetCh11transcount Program the number of bus transfers a channel will perform before halting. Note that, if transfers are larger than one byte in size, this is not equal to the number of bytes transferred (see CTRL_DATA_SIZE). When the channel is active, reading this register shows the number of transfers remaining, updating automatically each time a write transfer completes. Writing this register sets the RELOAD value for the transfer counter. Each time this channel is triggered, the RELOAD value is copied into the live transfer counter. The channel can be started multiple times, and will perform the same number of transfers each time, as programmed by most recent write. The RELOAD value can be observed at CHx_DBG_TCR. If TRANS_COUNT is used as a trigger, the written value is used immediately as the length of the new transfer sequence, as well as being written to RELOAD.
func (r *RegisterCh11transcountType) SetCh11transcount(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh11transcountFieldCh11transcountMask)|(uint32(value)<<RegisterCh11transcountFieldCh11transcountShift))
}

// RegisterCh11ctrltrigType DMA Channel 11 Control and Status
type RegisterCh11ctrltrigType uint32

func (r *RegisterCh11ctrltrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh11ctrltrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCh11ctrltrigType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCh11ctrltrigType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)&^mask)
}

func (r *RegisterCh11ctrltrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh11ctrltrigFieldEnShift = 0
	RegisterCh11ctrltrigFieldEnMask  = 0x1
)

// GetEn DMA Channel Enable. When 1, the channel will respond to triggering events, which will cause it to become BUSY and start transferring data. When 0, the channel will ignore triggers, stop issuing transfers, and pause the current transfer sequence (i.e. BUSY will remain high if already high)
func (r *RegisterCh11ctrltrigType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh11ctrltrigFieldEnMask) != 0
}

// SetEn DMA Channel Enable. When 1, the channel will respond to triggering events, which will cause it to become BUSY and start transferring data. When 0, the channel will ignore triggers, stop issuing transfers, and pause the current transfer sequence (i.e. BUSY will remain high if already high)
func (r *RegisterCh11ctrltrigType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffe)|RegisterCh11ctrltrigFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffe)&^RegisterCh11ctrltrigFieldEnMask)
	}
}

const (
	RegisterCh11ctrltrigFieldHighpriorityShift = 1
	RegisterCh11ctrltrigFieldHighpriorityMask  = 0x2
)

// GetHighpriority HIGH_PRIORITY gives a channel preferential treatment in issue scheduling: in each scheduling round, all high priority channels are considered first, and then only a single low priority channel, before returning to the high priority channels. This only affects the order in which the DMA schedules channels. The DMA's bus priority is not changed. If the DMA is not saturated then a low priority channel will see no loss of throughput.
func (r *RegisterCh11ctrltrigType) GetHighpriority() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh11ctrltrigFieldHighpriorityMask) != 0
}

// SetHighpriority HIGH_PRIORITY gives a channel preferential treatment in issue scheduling: in each scheduling round, all high priority channels are considered first, and then only a single low priority channel, before returning to the high priority channels. This only affects the order in which the DMA schedules channels. The DMA's bus priority is not changed. If the DMA is not saturated then a low priority channel will see no loss of throughput.
func (r *RegisterCh11ctrltrigType) SetHighpriority(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffd)|RegisterCh11ctrltrigFieldHighpriorityMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffffd)&^RegisterCh11ctrltrigFieldHighpriorityMask)
	}
}

type RegisterCh11ctrltrigFieldData_sizeEnumType uint8

const (
	RegisterCh11ctrltrigFieldDatasizeEnumSize_byte     RegisterCh11ctrltrigFieldData_sizeEnumType = 0x0
	RegisterCh11ctrltrigFieldDatasizeEnumSize_halfword RegisterCh11ctrltrigFieldData_sizeEnumType = 0x1
	RegisterCh11ctrltrigFieldDatasizeEnumSize_word     RegisterCh11ctrltrigFieldData_sizeEnumType = 0x2

	RegisterCh11ctrltrigFieldDatasizeShift = 2
	RegisterCh11ctrltrigFieldDatasizeMask  = 0xc
)

// GetDatasize Set the size of each bus transfer (byte/halfword/word). READ_ADDR and WRITE_ADDR advance by this amount (1/2/4 bytes) with each transfer.
func (r *RegisterCh11ctrltrigType) GetDatasize() RegisterCh11ctrltrigFieldData_sizeEnumType {
	return RegisterCh11ctrltrigFieldData_sizeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh11ctrltrigFieldDatasizeMask) >> RegisterCh11ctrltrigFieldDatasizeShift)
}

// SetDatasize Set the size of each bus transfer (byte/halfword/word). READ_ADDR and WRITE_ADDR advance by this amount (1/2/4 bytes) with each transfer.
func (r *RegisterCh11ctrltrigType) SetDatasize(value RegisterCh11ctrltrigFieldData_sizeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffff3)|(uint32(value)<<RegisterCh11ctrltrigFieldDatasizeShift))
}

const (
	RegisterCh11ctrltrigFieldIncrreadShift = 4
	RegisterCh11ctrltrigFieldIncrreadMask  = 0x10
)

// GetIncrread If 1, the read address increments with each transfer. If 0, each read is directed to the same, initial address. Generally this should be disabled for peripheral-to-memory transfers.
func (r *RegisterCh11ctrltrigType) GetIncrread() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh11ctrltrigFieldIncrreadMask) != 0
}

// SetIncrread If 1, the read address increments with each transfer. If 0, each read is directed to the same, initial address. Generally this should be disabled for peripheral-to-memory transfers.
func (r *RegisterCh11ctrltrigType) SetIncrread(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffef)|RegisterCh11ctrltrigFieldIncrreadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffef)&^RegisterCh11ctrltrigFieldIncrreadMask)
	}
}

const (
	RegisterCh11ctrltrigFieldIncrwriteShift = 5
	RegisterCh11ctrltrigFieldIncrwriteMask  = 0x20
)

// GetIncrwrite If 1, the write address increments with each transfer. If 0, each write is directed to the same, initial address. Generally this should be disabled for memory-to-peripheral transfers.
func (r *RegisterCh11ctrltrigType) GetIncrwrite() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh11ctrltrigFieldIncrwriteMask) != 0
}

// SetIncrwrite If 1, the write address increments with each transfer. If 0, each write is directed to the same, initial address. Generally this should be disabled for memory-to-peripheral transfers.
func (r *RegisterCh11ctrltrigType) SetIncrwrite(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffdf)|RegisterCh11ctrltrigFieldIncrwriteMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffdf)&^RegisterCh11ctrltrigFieldIncrwriteMask)
	}
}

type RegisterCh11ctrltrigFieldRing_sizeEnumType uint8

const (
	RegisterCh11ctrltrigFieldRingsizeEnumRing_none RegisterCh11ctrltrigFieldRing_sizeEnumType = 0x0

	RegisterCh11ctrltrigFieldRingsizeShift = 6
	RegisterCh11ctrltrigFieldRingsizeMask  = 0x3c0
)

// GetRingsize Size of address wrap region. If 0, don't wrap. For values n > 0, only the lower n bits of the address will change. This wraps the address on a (1 << n) byte boundary, facilitating access to naturally-aligned ring buffers. Ring sizes between 2 and 32768 bytes are possible. This can apply to either read or write addresses, based on value of RING_SEL.
func (r *RegisterCh11ctrltrigType) GetRingsize() RegisterCh11ctrltrigFieldRing_sizeEnumType {
	return RegisterCh11ctrltrigFieldRing_sizeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh11ctrltrigFieldRingsizeMask) >> RegisterCh11ctrltrigFieldRingsizeShift)
}

// SetRingsize Size of address wrap region. If 0, don't wrap. For values n > 0, only the lower n bits of the address will change. This wraps the address on a (1 << n) byte boundary, facilitating access to naturally-aligned ring buffers. Ring sizes between 2 and 32768 bytes are possible. This can apply to either read or write addresses, based on value of RING_SEL.
func (r *RegisterCh11ctrltrigType) SetRingsize(value RegisterCh11ctrltrigFieldRing_sizeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffc3f)|(uint32(value)<<RegisterCh11ctrltrigFieldRingsizeShift))
}

const (
	RegisterCh11ctrltrigFieldRingselShift = 10
	RegisterCh11ctrltrigFieldRingselMask  = 0x400
)

// GetRingsel Select whether RING_SIZE applies to read or write addresses. If 0, read addresses are wrapped on a (1 << RING_SIZE) boundary. If 1, write addresses are wrapped.
func (r *RegisterCh11ctrltrigType) GetRingsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh11ctrltrigFieldRingselMask) != 0
}

// SetRingsel Select whether RING_SIZE applies to read or write addresses. If 0, read addresses are wrapped on a (1 << RING_SIZE) boundary. If 1, write addresses are wrapped.
func (r *RegisterCh11ctrltrigType) SetRingsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffbff)|RegisterCh11ctrltrigFieldRingselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfffbff)&^RegisterCh11ctrltrigFieldRingselMask)
	}
}

const (
	RegisterCh11ctrltrigFieldChaintoShift = 11
	RegisterCh11ctrltrigFieldChaintoMask  = 0x7800
)

// GetChainto When this channel completes, it will trigger the channel indicated by CHAIN_TO. Disable by setting CHAIN_TO = _(this channel)_.
func (r *RegisterCh11ctrltrigType) GetChainto() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh11ctrltrigFieldChaintoMask) >> RegisterCh11ctrltrigFieldChaintoShift)
}

// SetChainto When this channel completes, it will trigger the channel indicated by CHAIN_TO. Disable by setting CHAIN_TO = _(this channel)_.
func (r *RegisterCh11ctrltrigType) SetChainto(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xff87ff)|(uint32(value)<<RegisterCh11ctrltrigFieldChaintoShift))
}

type RegisterCh11ctrltrigFieldTreq_selEnumType uint8

const (
	// RegisterCh11ctrltrigFieldTreqselEnumPio0_tx0 Select PIO0's TX FIFO 0 as TREQ
	RegisterCh11ctrltrigFieldTreqselEnumPio0_tx0 RegisterCh11ctrltrigFieldTreq_selEnumType = 0x0

	// RegisterCh11ctrltrigFieldTreqselEnumPio0_tx1 Select PIO0's TX FIFO 1 as TREQ
	RegisterCh11ctrltrigFieldTreqselEnumPio0_tx1 RegisterCh11ctrltrigFieldTreq_selEnumType = 0x1

	// RegisterCh11ctrltrigFieldTreqselEnumPio0_tx2 Select PIO0's TX FIFO 2 as TREQ
	RegisterCh11ctrltrigFieldTreqselEnumPio0_tx2 RegisterCh11ctrltrigFieldTreq_selEnumType = 0x2

	// RegisterCh11ctrltrigFieldTreqselEnumPio0_tx3 Select PIO0's TX FIFO 3 as TREQ
	RegisterCh11ctrltrigFieldTreqselEnumPio0_tx3 RegisterCh11ctrltrigFieldTreq_selEnumType = 0x3

	// RegisterCh11ctrltrigFieldTreqselEnumPio0_rx0 Select PIO0's RX FIFO 0 as TREQ
	RegisterCh11ctrltrigFieldTreqselEnumPio0_rx0 RegisterCh11ctrltrigFieldTreq_selEnumType = 0x4

	// RegisterCh11ctrltrigFieldTreqselEnumPio0_rx1 Select PIO0's RX FIFO 1 as TREQ
	RegisterCh11ctrltrigFieldTreqselEnumPio0_rx1 RegisterCh11ctrltrigFieldTreq_selEnumType = 0x5

	// RegisterCh11ctrltrigFieldTreqselEnumPio0_rx2 Select PIO0's RX FIFO 2 as TREQ
	RegisterCh11ctrltrigFieldTreqselEnumPio0_rx2 RegisterCh11ctrltrigFieldTreq_selEnumType = 0x6

	// RegisterCh11ctrltrigFieldTreqselEnumPio0_rx3 Select PIO0's RX FIFO 3 as TREQ
	RegisterCh11ctrltrigFieldTreqselEnumPio0_rx3 RegisterCh11ctrltrigFieldTreq_selEnumType = 0x7

	// RegisterCh11ctrltrigFieldTreqselEnumPio1_tx0 Select PIO1's TX FIFO 0 as TREQ
	RegisterCh11ctrltrigFieldTreqselEnumPio1_tx0 RegisterCh11ctrltrigFieldTreq_selEnumType = 0x8

	// RegisterCh11ctrltrigFieldTreqselEnumPio1_tx1 Select PIO1's TX FIFO 1 as TREQ
	RegisterCh11ctrltrigFieldTreqselEnumPio1_tx1 RegisterCh11ctrltrigFieldTreq_selEnumType = 0x9

	// RegisterCh11ctrltrigFieldTreqselEnumPio1_tx2 Select PIO1's TX FIFO 2 as TREQ
	RegisterCh11ctrltrigFieldTreqselEnumPio1_tx2 RegisterCh11ctrltrigFieldTreq_selEnumType = 0xa

	// RegisterCh11ctrltrigFieldTreqselEnumPio1_tx3 Select PIO1's TX FIFO 3 as TREQ
	RegisterCh11ctrltrigFieldTreqselEnumPio1_tx3 RegisterCh11ctrltrigFieldTreq_selEnumType = 0xb

	// RegisterCh11ctrltrigFieldTreqselEnumPio1_rx0 Select PIO1's RX FIFO 0 as TREQ
	RegisterCh11ctrltrigFieldTreqselEnumPio1_rx0 RegisterCh11ctrltrigFieldTreq_selEnumType = 0xc

	// RegisterCh11ctrltrigFieldTreqselEnumPio1_rx1 Select PIO1's RX FIFO 1 as TREQ
	RegisterCh11ctrltrigFieldTreqselEnumPio1_rx1 RegisterCh11ctrltrigFieldTreq_selEnumType = 0xd

	// RegisterCh11ctrltrigFieldTreqselEnumPio1_rx2 Select PIO1's RX FIFO 2 as TREQ
	RegisterCh11ctrltrigFieldTreqselEnumPio1_rx2 RegisterCh11ctrltrigFieldTreq_selEnumType = 0xe

	// RegisterCh11ctrltrigFieldTreqselEnumPio1_rx3 Select PIO1's RX FIFO 3 as TREQ
	RegisterCh11ctrltrigFieldTreqselEnumPio1_rx3 RegisterCh11ctrltrigFieldTreq_selEnumType = 0xf

	// RegisterCh11ctrltrigFieldTreqselEnumSpi0_tx Select SPI0's TX FIFO as TREQ
	RegisterCh11ctrltrigFieldTreqselEnumSpi0_tx RegisterCh11ctrltrigFieldTreq_selEnumType = 0x10

	// RegisterCh11ctrltrigFieldTreqselEnumSpi0_rx Select SPI0's RX FIFO as TREQ
	RegisterCh11ctrltrigFieldTreqselEnumSpi0_rx RegisterCh11ctrltrigFieldTreq_selEnumType = 0x11

	// RegisterCh11ctrltrigFieldTreqselEnumSpi1_tx Select SPI1's TX FIFO as TREQ
	RegisterCh11ctrltrigFieldTreqselEnumSpi1_tx RegisterCh11ctrltrigFieldTreq_selEnumType = 0x12

	// RegisterCh11ctrltrigFieldTreqselEnumSpi1_rx Select SPI1's RX FIFO as TREQ
	RegisterCh11ctrltrigFieldTreqselEnumSpi1_rx RegisterCh11ctrltrigFieldTreq_selEnumType = 0x13

	// RegisterCh11ctrltrigFieldTreqselEnumUart0_tx Select UART0's TX FIFO as TREQ
	RegisterCh11ctrltrigFieldTreqselEnumUart0_tx RegisterCh11ctrltrigFieldTreq_selEnumType = 0x14

	// RegisterCh11ctrltrigFieldTreqselEnumUart0_rx Select UART0's RX FIFO as TREQ
	RegisterCh11ctrltrigFieldTreqselEnumUart0_rx RegisterCh11ctrltrigFieldTreq_selEnumType = 0x15

	// RegisterCh11ctrltrigFieldTreqselEnumUart1_tx Select UART1's TX FIFO as TREQ
	RegisterCh11ctrltrigFieldTreqselEnumUart1_tx RegisterCh11ctrltrigFieldTreq_selEnumType = 0x16

	// RegisterCh11ctrltrigFieldTreqselEnumUart1_rx Select UART1's RX FIFO as TREQ
	RegisterCh11ctrltrigFieldTreqselEnumUart1_rx RegisterCh11ctrltrigFieldTreq_selEnumType = 0x17

	// RegisterCh11ctrltrigFieldTreqselEnumPwm_wrap0 Select PWM Counter 0's Wrap Value as TREQ
	RegisterCh11ctrltrigFieldTreqselEnumPwm_wrap0 RegisterCh11ctrltrigFieldTreq_selEnumType = 0x18

	// RegisterCh11ctrltrigFieldTreqselEnumPwm_wrap1 Select PWM Counter 1's Wrap Value as TREQ
	RegisterCh11ctrltrigFieldTreqselEnumPwm_wrap1 RegisterCh11ctrltrigFieldTreq_selEnumType = 0x19

	// RegisterCh11ctrltrigFieldTreqselEnumPwm_wrap2 Select PWM Counter 2's Wrap Value as TREQ
	RegisterCh11ctrltrigFieldTreqselEnumPwm_wrap2 RegisterCh11ctrltrigFieldTreq_selEnumType = 0x1a

	// RegisterCh11ctrltrigFieldTreqselEnumPwm_wrap3 Select PWM Counter 3's Wrap Value as TREQ
	RegisterCh11ctrltrigFieldTreqselEnumPwm_wrap3 RegisterCh11ctrltrigFieldTreq_selEnumType = 0x1b

	// RegisterCh11ctrltrigFieldTreqselEnumPwm_wrap4 Select PWM Counter 4's Wrap Value as TREQ
	RegisterCh11ctrltrigFieldTreqselEnumPwm_wrap4 RegisterCh11ctrltrigFieldTreq_selEnumType = 0x1c

	// RegisterCh11ctrltrigFieldTreqselEnumPwm_wrap5 Select PWM Counter 5's Wrap Value as TREQ
	RegisterCh11ctrltrigFieldTreqselEnumPwm_wrap5 RegisterCh11ctrltrigFieldTreq_selEnumType = 0x1d

	// RegisterCh11ctrltrigFieldTreqselEnumPwm_wrap6 Select PWM Counter 6's Wrap Value as TREQ
	RegisterCh11ctrltrigFieldTreqselEnumPwm_wrap6 RegisterCh11ctrltrigFieldTreq_selEnumType = 0x1e

	// RegisterCh11ctrltrigFieldTreqselEnumPwm_wrap7 Select PWM Counter 7's Wrap Value as TREQ
	RegisterCh11ctrltrigFieldTreqselEnumPwm_wrap7 RegisterCh11ctrltrigFieldTreq_selEnumType = 0x1f

	// RegisterCh11ctrltrigFieldTreqselEnumI2c0_tx Select I2C0's TX FIFO as TREQ
	RegisterCh11ctrltrigFieldTreqselEnumI2c0_tx RegisterCh11ctrltrigFieldTreq_selEnumType = 0x20

	// RegisterCh11ctrltrigFieldTreqselEnumI2c0_rx Select I2C0's RX FIFO as TREQ
	RegisterCh11ctrltrigFieldTreqselEnumI2c0_rx RegisterCh11ctrltrigFieldTreq_selEnumType = 0x21

	// RegisterCh11ctrltrigFieldTreqselEnumI2c1_tx Select I2C1's TX FIFO as TREQ
	RegisterCh11ctrltrigFieldTreqselEnumI2c1_tx RegisterCh11ctrltrigFieldTreq_selEnumType = 0x22

	// RegisterCh11ctrltrigFieldTreqselEnumI2c1_rx Select I2C1's RX FIFO as TREQ
	RegisterCh11ctrltrigFieldTreqselEnumI2c1_rx RegisterCh11ctrltrigFieldTreq_selEnumType = 0x23

	// RegisterCh11ctrltrigFieldTreqselEnumAdc Select the ADC as TREQ
	RegisterCh11ctrltrigFieldTreqselEnumAdc RegisterCh11ctrltrigFieldTreq_selEnumType = 0x24

	// RegisterCh11ctrltrigFieldTreqselEnumXip_stream Select the XIP Streaming FIFO as TREQ
	RegisterCh11ctrltrigFieldTreqselEnumXip_stream RegisterCh11ctrltrigFieldTreq_selEnumType = 0x25

	// RegisterCh11ctrltrigFieldTreqselEnumXip_ssitx Select the XIP SSI TX FIFO as TREQ
	RegisterCh11ctrltrigFieldTreqselEnumXip_ssitx RegisterCh11ctrltrigFieldTreq_selEnumType = 0x26

	// RegisterCh11ctrltrigFieldTreqselEnumXip_ssirx Select the XIP SSI RX FIFO as TREQ
	RegisterCh11ctrltrigFieldTreqselEnumXip_ssirx RegisterCh11ctrltrigFieldTreq_selEnumType = 0x27

	// RegisterCh11ctrltrigFieldTreqselEnumTimer0 Select Timer 0 as TREQ
	RegisterCh11ctrltrigFieldTreqselEnumTimer0 RegisterCh11ctrltrigFieldTreq_selEnumType = 0x3b

	// RegisterCh11ctrltrigFieldTreqselEnumTimer1 Select Timer 1 as TREQ
	RegisterCh11ctrltrigFieldTreqselEnumTimer1 RegisterCh11ctrltrigFieldTreq_selEnumType = 0x3c

	// RegisterCh11ctrltrigFieldTreqselEnumTimer2 Select Timer 2 as TREQ (Optional)
	RegisterCh11ctrltrigFieldTreqselEnumTimer2 RegisterCh11ctrltrigFieldTreq_selEnumType = 0x3d

	// RegisterCh11ctrltrigFieldTreqselEnumTimer3 Select Timer 3 as TREQ (Optional)
	RegisterCh11ctrltrigFieldTreqselEnumTimer3 RegisterCh11ctrltrigFieldTreq_selEnumType = 0x3e

	// RegisterCh11ctrltrigFieldTreqselEnumPermanent Permanent request, for unpaced transfers.
	RegisterCh11ctrltrigFieldTreqselEnumPermanent RegisterCh11ctrltrigFieldTreq_selEnumType = 0x3f

	RegisterCh11ctrltrigFieldTreqselShift = 15
	RegisterCh11ctrltrigFieldTreqselMask  = 0x1f8000
)

// GetTreqsel Select a Transfer Request signal. The channel uses the transfer request signal to pace its data transfer rate. Sources for TREQ signals are internal (TIMERS) or external (DREQ, a Data Request from the system). 0x0 to 0x3a -> select DREQ n as TREQ
func (r *RegisterCh11ctrltrigType) GetTreqsel() RegisterCh11ctrltrigFieldTreq_selEnumType {
	return RegisterCh11ctrltrigFieldTreq_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh11ctrltrigFieldTreqselMask) >> RegisterCh11ctrltrigFieldTreqselShift)
}

// SetTreqsel Select a Transfer Request signal. The channel uses the transfer request signal to pace its data transfer rate. Sources for TREQ signals are internal (TIMERS) or external (DREQ, a Data Request from the system). 0x0 to 0x3a -> select DREQ n as TREQ
func (r *RegisterCh11ctrltrigType) SetTreqsel(value RegisterCh11ctrltrigFieldTreq_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xe07fff)|(uint32(value)<<RegisterCh11ctrltrigFieldTreqselShift))
}

const (
	RegisterCh11ctrltrigFieldIrqquietShift = 21
	RegisterCh11ctrltrigFieldIrqquietMask  = 0x200000
)

// GetIrqquiet In QUIET mode, the channel does not generate IRQs at the end of every transfer block. Instead, an IRQ is raised when NULL is written to a trigger register, indicating the end of a control block chain. This reduces the number of interrupts to be serviced by the CPU when transferring a DMA chain of many small control blocks.
func (r *RegisterCh11ctrltrigType) GetIrqquiet() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh11ctrltrigFieldIrqquietMask) != 0
}

// SetIrqquiet In QUIET mode, the channel does not generate IRQs at the end of every transfer block. Instead, an IRQ is raised when NULL is written to a trigger register, indicating the end of a control block chain. This reduces the number of interrupts to be serviced by the CPU when transferring a DMA chain of many small control blocks.
func (r *RegisterCh11ctrltrigType) SetIrqquiet(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdfffff)|RegisterCh11ctrltrigFieldIrqquietMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdfffff)&^RegisterCh11ctrltrigFieldIrqquietMask)
	}
}

const (
	RegisterCh11ctrltrigFieldBswapShift = 22
	RegisterCh11ctrltrigFieldBswapMask  = 0x400000
)

// GetBswap Apply byte-swap transformation to DMA data. For byte data, this has no effect. For halfword data, the two bytes of each halfword are swapped. For word data, the four bytes of each word are swapped to reverse order.
func (r *RegisterCh11ctrltrigType) GetBswap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh11ctrltrigFieldBswapMask) != 0
}

// SetBswap Apply byte-swap transformation to DMA data. For byte data, this has no effect. For halfword data, the two bytes of each halfword are swapped. For word data, the four bytes of each word are swapped to reverse order.
func (r *RegisterCh11ctrltrigType) SetBswap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbfffff)|RegisterCh11ctrltrigFieldBswapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xbfffff)&^RegisterCh11ctrltrigFieldBswapMask)
	}
}

const (
	RegisterCh11ctrltrigFieldSniffenShift = 23
	RegisterCh11ctrltrigFieldSniffenMask  = 0x800000
)

// GetSniffen If 1, this channel's data transfers are visible to the sniff hardware, and each transfer will advance the state of the checksum. This only applies if the sniff hardware is enabled, and has this channel selected. This allows checksum to be enabled or disabled on a per-control- block basis.
func (r *RegisterCh11ctrltrigType) GetSniffen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh11ctrltrigFieldSniffenMask) != 0
}

// SetSniffen If 1, this channel's data transfers are visible to the sniff hardware, and each transfer will advance the state of the checksum. This only applies if the sniff hardware is enabled, and has this channel selected. This allows checksum to be enabled or disabled on a per-control- block basis.
func (r *RegisterCh11ctrltrigType) SetSniffen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fffff)|RegisterCh11ctrltrigFieldSniffenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7fffff)&^RegisterCh11ctrltrigFieldSniffenMask)
	}
}

const (
	RegisterCh11ctrltrigFieldBusyShift = 24
	RegisterCh11ctrltrigFieldBusyMask  = 0x1000000
)

// GetBusy This flag goes high when the channel starts a new transfer sequence, and low when the last transfer of that sequence completes. Clearing EN while BUSY is high pauses the channel, and BUSY will stay high while paused. To terminate a sequence early (and clear the BUSY flag), see CHAN_ABORT.
func (r *RegisterCh11ctrltrigType) GetBusy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh11ctrltrigFieldBusyMask) != 0
}

const (
	RegisterCh11ctrltrigFieldWriteerrorShift = 29
	RegisterCh11ctrltrigFieldWriteerrorMask  = 0x20000000
)

// GetWriteerror If 1, the channel received a write bus error. Write one to clear. WRITE_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 5 transfers later)
func (r *RegisterCh11ctrltrigType) GetWriteerror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh11ctrltrigFieldWriteerrorMask) != 0
}

// ClearWriteerror If 1, the channel received a write bus error. Write one to clear. WRITE_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 5 transfers later)
//
// ClearWriteerror clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCh11ctrltrigType) ClearWriteerror() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)|RegisterCh11ctrltrigFieldWriteerrorMask)
}

const (
	RegisterCh11ctrltrigFieldReaderrorShift = 30
	RegisterCh11ctrltrigFieldReaderrorMask  = 0x40000000
)

// GetReaderror If 1, the channel received a read bus error. Write one to clear. READ_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 3 transfers later)
func (r *RegisterCh11ctrltrigType) GetReaderror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh11ctrltrigFieldReaderrorMask) != 0
}

// ClearReaderror If 1, the channel received a read bus error. Write one to clear. READ_ADDR shows the approximate address where the bus error was encountered (will not be earlier, or more than 3 transfers later)
//
// ClearReaderror clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCh11ctrltrigType) ClearReaderror() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xffffff)|RegisterCh11ctrltrigFieldReaderrorMask)
}

const (
	RegisterCh11ctrltrigFieldAhberrorShift = 31
	RegisterCh11ctrltrigFieldAhberrorMask  = 0x80000000
)

// GetAhberror Logical OR of the READ_ERROR and WRITE_ERROR flags. The channel halts when it encounters any bus error, and always raises its channel IRQ flag.
func (r *RegisterCh11ctrltrigType) GetAhberror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh11ctrltrigFieldAhberrorMask) != 0
}

// RegisterCh11al1ctrlType Alias for channel 11 CTRL register
type RegisterCh11al1ctrlType uint32

func (r *RegisterCh11al1ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh11al1ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh11al1ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh11al1ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh11al1ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh11al1ctrlFieldCh11al1ctrlShift = 0
	RegisterCh11al1ctrlFieldCh11al1ctrlMask  = 0xffffffff
)

func (r *RegisterCh11al1ctrlType) GetCh11al1ctrl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh11al1ctrlFieldCh11al1ctrlMask) >> RegisterCh11al1ctrlFieldCh11al1ctrlShift)
}

func (r *RegisterCh11al1ctrlType) SetCh11al1ctrl(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh11al1ctrlFieldCh11al1ctrlMask)|(uint32(value)<<RegisterCh11al1ctrlFieldCh11al1ctrlShift))
}

// RegisterCh11al1readaddrType Alias for channel 11 READ_ADDR register
type RegisterCh11al1readaddrType uint32

func (r *RegisterCh11al1readaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh11al1readaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh11al1readaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh11al1readaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh11al1readaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh11al1readaddrFieldCh11al1readaddrShift = 0
	RegisterCh11al1readaddrFieldCh11al1readaddrMask  = 0xffffffff
)

func (r *RegisterCh11al1readaddrType) GetCh11al1readaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh11al1readaddrFieldCh11al1readaddrMask) >> RegisterCh11al1readaddrFieldCh11al1readaddrShift)
}

func (r *RegisterCh11al1readaddrType) SetCh11al1readaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh11al1readaddrFieldCh11al1readaddrMask)|(uint32(value)<<RegisterCh11al1readaddrFieldCh11al1readaddrShift))
}

// RegisterCh11al1writeaddrType Alias for channel 11 WRITE_ADDR register
type RegisterCh11al1writeaddrType uint32

func (r *RegisterCh11al1writeaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh11al1writeaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh11al1writeaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh11al1writeaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh11al1writeaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh11al1writeaddrFieldCh11al1writeaddrShift = 0
	RegisterCh11al1writeaddrFieldCh11al1writeaddrMask  = 0xffffffff
)

func (r *RegisterCh11al1writeaddrType) GetCh11al1writeaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh11al1writeaddrFieldCh11al1writeaddrMask) >> RegisterCh11al1writeaddrFieldCh11al1writeaddrShift)
}

func (r *RegisterCh11al1writeaddrType) SetCh11al1writeaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh11al1writeaddrFieldCh11al1writeaddrMask)|(uint32(value)<<RegisterCh11al1writeaddrFieldCh11al1writeaddrShift))
}

// RegisterCh11al1transcounttrigType Alias for channel 11 TRANS_COUNT register This is a trigger register (0xc). Writing a nonzero value will reload the channel counter and start the channel.
type RegisterCh11al1transcounttrigType uint32

func (r *RegisterCh11al1transcounttrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh11al1transcounttrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh11al1transcounttrigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh11al1transcounttrigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh11al1transcounttrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh11al1transcounttrigFieldCh11al1transcounttrigShift = 0
	RegisterCh11al1transcounttrigFieldCh11al1transcounttrigMask  = 0xffffffff
)

func (r *RegisterCh11al1transcounttrigType) GetCh11al1transcounttrig() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh11al1transcounttrigFieldCh11al1transcounttrigMask) >> RegisterCh11al1transcounttrigFieldCh11al1transcounttrigShift)
}

func (r *RegisterCh11al1transcounttrigType) SetCh11al1transcounttrig(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh11al1transcounttrigFieldCh11al1transcounttrigMask)|(uint32(value)<<RegisterCh11al1transcounttrigFieldCh11al1transcounttrigShift))
}

// RegisterCh11al2ctrlType Alias for channel 11 CTRL register
type RegisterCh11al2ctrlType uint32

func (r *RegisterCh11al2ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh11al2ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh11al2ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh11al2ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh11al2ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh11al2ctrlFieldCh11al2ctrlShift = 0
	RegisterCh11al2ctrlFieldCh11al2ctrlMask  = 0xffffffff
)

func (r *RegisterCh11al2ctrlType) GetCh11al2ctrl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh11al2ctrlFieldCh11al2ctrlMask) >> RegisterCh11al2ctrlFieldCh11al2ctrlShift)
}

func (r *RegisterCh11al2ctrlType) SetCh11al2ctrl(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh11al2ctrlFieldCh11al2ctrlMask)|(uint32(value)<<RegisterCh11al2ctrlFieldCh11al2ctrlShift))
}

// RegisterCh11al2transcountType Alias for channel 11 TRANS_COUNT register
type RegisterCh11al2transcountType uint32

func (r *RegisterCh11al2transcountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh11al2transcountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh11al2transcountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh11al2transcountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh11al2transcountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh11al2transcountFieldCh11al2transcountShift = 0
	RegisterCh11al2transcountFieldCh11al2transcountMask  = 0xffffffff
)

func (r *RegisterCh11al2transcountType) GetCh11al2transcount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh11al2transcountFieldCh11al2transcountMask) >> RegisterCh11al2transcountFieldCh11al2transcountShift)
}

func (r *RegisterCh11al2transcountType) SetCh11al2transcount(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh11al2transcountFieldCh11al2transcountMask)|(uint32(value)<<RegisterCh11al2transcountFieldCh11al2transcountShift))
}

// RegisterCh11al2readaddrType Alias for channel 11 READ_ADDR register
type RegisterCh11al2readaddrType uint32

func (r *RegisterCh11al2readaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh11al2readaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh11al2readaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh11al2readaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh11al2readaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh11al2readaddrFieldCh11al2readaddrShift = 0
	RegisterCh11al2readaddrFieldCh11al2readaddrMask  = 0xffffffff
)

func (r *RegisterCh11al2readaddrType) GetCh11al2readaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh11al2readaddrFieldCh11al2readaddrMask) >> RegisterCh11al2readaddrFieldCh11al2readaddrShift)
}

func (r *RegisterCh11al2readaddrType) SetCh11al2readaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh11al2readaddrFieldCh11al2readaddrMask)|(uint32(value)<<RegisterCh11al2readaddrFieldCh11al2readaddrShift))
}

// RegisterCh11al2writeaddrtrigType Alias for channel 11 WRITE_ADDR register This is a trigger register (0xc). Writing a nonzero value will reload the channel counter and start the channel.
type RegisterCh11al2writeaddrtrigType uint32

func (r *RegisterCh11al2writeaddrtrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh11al2writeaddrtrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh11al2writeaddrtrigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh11al2writeaddrtrigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh11al2writeaddrtrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh11al2writeaddrtrigFieldCh11al2writeaddrtrigShift = 0
	RegisterCh11al2writeaddrtrigFieldCh11al2writeaddrtrigMask  = 0xffffffff
)

func (r *RegisterCh11al2writeaddrtrigType) GetCh11al2writeaddrtrig() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh11al2writeaddrtrigFieldCh11al2writeaddrtrigMask) >> RegisterCh11al2writeaddrtrigFieldCh11al2writeaddrtrigShift)
}

func (r *RegisterCh11al2writeaddrtrigType) SetCh11al2writeaddrtrig(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh11al2writeaddrtrigFieldCh11al2writeaddrtrigMask)|(uint32(value)<<RegisterCh11al2writeaddrtrigFieldCh11al2writeaddrtrigShift))
}

// RegisterCh11al3ctrlType Alias for channel 11 CTRL register
type RegisterCh11al3ctrlType uint32

func (r *RegisterCh11al3ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh11al3ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh11al3ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh11al3ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh11al3ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh11al3ctrlFieldCh11al3ctrlShift = 0
	RegisterCh11al3ctrlFieldCh11al3ctrlMask  = 0xffffffff
)

func (r *RegisterCh11al3ctrlType) GetCh11al3ctrl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh11al3ctrlFieldCh11al3ctrlMask) >> RegisterCh11al3ctrlFieldCh11al3ctrlShift)
}

func (r *RegisterCh11al3ctrlType) SetCh11al3ctrl(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh11al3ctrlFieldCh11al3ctrlMask)|(uint32(value)<<RegisterCh11al3ctrlFieldCh11al3ctrlShift))
}

// RegisterCh11al3writeaddrType Alias for channel 11 WRITE_ADDR register
type RegisterCh11al3writeaddrType uint32

func (r *RegisterCh11al3writeaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh11al3writeaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh11al3writeaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh11al3writeaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh11al3writeaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh11al3writeaddrFieldCh11al3writeaddrShift = 0
	RegisterCh11al3writeaddrFieldCh11al3writeaddrMask  = 0xffffffff
)

func (r *RegisterCh11al3writeaddrType) GetCh11al3writeaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh11al3writeaddrFieldCh11al3writeaddrMask) >> RegisterCh11al3writeaddrFieldCh11al3writeaddrShift)
}

func (r *RegisterCh11al3writeaddrType) SetCh11al3writeaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh11al3writeaddrFieldCh11al3writeaddrMask)|(uint32(value)<<RegisterCh11al3writeaddrFieldCh11al3writeaddrShift))
}

// RegisterCh11al3transcountType Alias for channel 11 TRANS_COUNT register
type RegisterCh11al3transcountType uint32

func (r *RegisterCh11al3transcountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh11al3transcountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh11al3transcountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh11al3transcountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh11al3transcountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh11al3transcountFieldCh11al3transcountShift = 0
	RegisterCh11al3transcountFieldCh11al3transcountMask  = 0xffffffff
)

func (r *RegisterCh11al3transcountType) GetCh11al3transcount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh11al3transcountFieldCh11al3transcountMask) >> RegisterCh11al3transcountFieldCh11al3transcountShift)
}

func (r *RegisterCh11al3transcountType) SetCh11al3transcount(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh11al3transcountFieldCh11al3transcountMask)|(uint32(value)<<RegisterCh11al3transcountFieldCh11al3transcountShift))
}

// RegisterCh11al3readaddrtrigType Alias for channel 11 READ_ADDR register This is a trigger register (0xc). Writing a nonzero value will reload the channel counter and start the channel.
type RegisterCh11al3readaddrtrigType uint32

func (r *RegisterCh11al3readaddrtrigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh11al3readaddrtrigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh11al3readaddrtrigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh11al3readaddrtrigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh11al3readaddrtrigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh11al3readaddrtrigFieldCh11al3readaddrtrigShift = 0
	RegisterCh11al3readaddrtrigFieldCh11al3readaddrtrigMask  = 0xffffffff
)

func (r *RegisterCh11al3readaddrtrigType) GetCh11al3readaddrtrig() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh11al3readaddrtrigFieldCh11al3readaddrtrigMask) >> RegisterCh11al3readaddrtrigFieldCh11al3readaddrtrigShift)
}

func (r *RegisterCh11al3readaddrtrigType) SetCh11al3readaddrtrig(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh11al3readaddrtrigFieldCh11al3readaddrtrigMask)|(uint32(value)<<RegisterCh11al3readaddrtrigFieldCh11al3readaddrtrigShift))
}

// RegisterIntrType Interrupt Status (raw)
type RegisterIntrType uint32

func (r *RegisterIntrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIntrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntrFieldIntrShift = 0
	RegisterIntrFieldIntrMask  = 0xffff
)

// GetIntr Raw interrupt status for DMA Channels 0..15. Bit n corresponds to channel n. Ignores any masking or forcing. Channel interrupts can be cleared by writing a bit mask to INTR, INTS0 or INTS1. Channel interrupts can be routed to either of two system-level IRQs based on INTE0 and INTE1. This can be used vector different channel interrupts to different ISRs: this might be done to allow NVIC IRQ preemption for more time-critical channels, or to spread IRQ load across different cores. It is also valid to ignore this behaviour and just use INTE0/INTS0/IRQ 0.
func (r *RegisterIntrType) GetIntr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldIntrMask) >> RegisterIntrFieldIntrShift)
}

// ClearIntr Raw interrupt status for DMA Channels 0..15. Bit n corresponds to channel n. Ignores any masking or forcing. Channel interrupts can be cleared by writing a bit mask to INTR, INTS0 or INTS1. Channel interrupts can be routed to either of two system-level IRQs based on INTE0 and INTE1. This can be used vector different channel interrupts to different ISRs: this might be done to allow NVIC IRQ preemption for more time-critical channels, or to spread IRQ load across different cores. It is also valid to ignore this behaviour and just use INTE0/INTS0/IRQ 0.
//
// ClearIntr clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterIntrType) ClearIntr(bits uint16) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterIntrFieldIntrShift) & RegisterIntrFieldIntrMask))
}

// RegisterInte0Type Interrupt Enables for IRQ 0
type RegisterInte0Type uint32

func (r *RegisterInte0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInte0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInte0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInte0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInte0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInte0FieldInte0Shift = 0
	RegisterInte0FieldInte0Mask  = 0xffff
)

// GetInte0 Set bit n to pass interrupts from channel n to DMA IRQ 0.
func (r *RegisterInte0Type) GetInte0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterInte0FieldInte0Mask) >> RegisterInte0FieldInte0Shift)
}

// SetInte0 Set bit n to pass interrupts from channel n to DMA IRQ 0.
func (r *RegisterInte0Type) SetInte0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInte0FieldInte0Mask)|(uint32(value)<<RegisterInte0FieldInte0Shift))
}

// RegisterIntf0Type Force Interrupts
type RegisterIntf0Type uint32

func (r *RegisterIntf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntf0FieldIntf0Shift = 0
	RegisterIntf0FieldIntf0Mask  = 0xffff
)

// GetIntf0 Write 1s to force the corresponding bits in INTE0. The interrupt remains asserted until INTF0 is cleared.
func (r *RegisterIntf0Type) GetIntf0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIntf0FieldIntf0Mask) >> RegisterIntf0FieldIntf0Shift)
}

// SetIntf0 Write 1s to force the corresponding bits in INTE0. The interrupt remains asserted until INTF0 is cleared.
func (r *RegisterIntf0Type) SetIntf0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIntf0FieldIntf0Mask)|(uint32(value)<<RegisterIntf0FieldIntf0Shift))
}

// RegisterInts0Type Interrupt Status for IRQ 0
type RegisterInts0Type uint32

func (r *RegisterInts0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInts0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterInts0Type) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterInts0Type) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterInts0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInts0FieldInts0Shift = 0
	RegisterInts0FieldInts0Mask  = 0xffff
)

// GetInts0 Indicates active channel interrupt requests which are currently causing IRQ 0 to be asserted. Channel interrupts can be cleared by writing a bit mask here.
func (r *RegisterInts0Type) GetInts0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterInts0FieldInts0Mask) >> RegisterInts0FieldInts0Shift)
}

// ClearInts0 Indicates active channel interrupt requests which are currently causing IRQ 0 to be asserted. Channel interrupts can be cleared by writing a bit mask here.
//
// ClearInts0 clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterInts0Type) ClearInts0(bits uint16) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterInts0FieldInts0Shift) & RegisterInts0FieldInts0Mask))
}

// RegisterInte1Type Interrupt Enables for IRQ 1
type RegisterInte1Type uint32

func (r *RegisterInte1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInte1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInte1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInte1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInte1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInte1FieldInte1Shift = 0
	RegisterInte1FieldInte1Mask  = 0xffff
)

// GetInte1 Set bit n to pass interrupts from channel n to DMA IRQ 1.
func (r *RegisterInte1Type) GetInte1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterInte1FieldInte1Mask) >> RegisterInte1FieldInte1Shift)
}

// SetInte1 Set bit n to pass interrupts from channel n to DMA IRQ 1.
func (r *RegisterInte1Type) SetInte1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInte1FieldInte1Mask)|(uint32(value)<<RegisterInte1FieldInte1Shift))
}

// RegisterIntf1Type Force Interrupts for IRQ 1
type RegisterIntf1Type uint32

func (r *RegisterIntf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntf1FieldIntf1Shift = 0
	RegisterIntf1FieldIntf1Mask  = 0xffff
)

// GetIntf1 Write 1s to force the corresponding bits in INTE0. The interrupt remains asserted until INTF0 is cleared.
func (r *RegisterIntf1Type) GetIntf1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIntf1FieldIntf1Mask) >> RegisterIntf1FieldIntf1Shift)
}

// SetIntf1 Write 1s to force the corresponding bits in INTE0. The interrupt remains asserted until INTF0 is cleared.
func (r *RegisterIntf1Type) SetIntf1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIntf1FieldIntf1Mask)|(uint32(value)<<RegisterIntf1FieldIntf1Shift))
}

// RegisterInts1Type Interrupt Status (masked) for IRQ 1
type RegisterInts1Type uint32

func (r *RegisterInts1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInts1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterInts1Type) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterInts1Type) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterInts1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInts1FieldInts1Shift = 0
	RegisterInts1FieldInts1Mask  = 0xffff
)

// GetInts1 Indicates active channel interrupt requests which are currently causing IRQ 1 to be asserted. Channel interrupts can be cleared by writing a bit mask here.
func (r *RegisterInts1Type) GetInts1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterInts1FieldInts1Mask) >> RegisterInts1FieldInts1Shift)
}

// ClearInts1 Indicates active channel interrupt requests which are currently causing IRQ 1 to be asserted. Channel interrupts can be cleared by writing a bit mask here.
//
// ClearInts1 clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterInts1Type) ClearInts1(bits uint16) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterInts1FieldInts1Shift) & RegisterInts1FieldInts1Mask))
}

// RegisterTimer0Type Pacing (X/Y) Fractional Timer The pacing timer produces TREQ assertions at a rate set by ((X/Y) * sys_clk). This equation is evaluated every sys_clk cycles and therefore can only generate TREQs at a rate of 1 per sys_clk (i.e. permanent TREQ) or less.
type RegisterTimer0Type uint32

func (r *RegisterTimer0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimer0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimer0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimer0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimer0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimer0FieldYShift = 0
	RegisterTimer0FieldYMask  = 0xffff
)

// GetY Pacing Timer Divisor. Specifies the Y value for the (X/Y) fractional timer.
func (r *RegisterTimer0Type) GetY() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer0FieldYMask) >> RegisterTimer0FieldYShift)
}

// SetY Pacing Timer Divisor. Specifies the Y value for the (X/Y) fractional timer.
func (r *RegisterTimer0Type) SetY(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer0FieldYMask)|(uint32(value)<<RegisterTimer0FieldYShift))
}

const (
	RegisterTimer0FieldXShift = 16
	RegisterTimer0FieldXMask  = 0xffff0000
)

// GetX Pacing Timer Dividend. Specifies the X value for the (X/Y) fractional timer.
func (r *RegisterTimer0Type) GetX() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer0FieldXMask) >> RegisterTimer0FieldXShift)
}

// SetX Pacing Timer Dividend. Specifies the X value for the (X/Y) fractional timer.
func (r *RegisterTimer0Type) SetX(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer0FieldXMask)|(uint32(value)<<RegisterTimer0FieldXShift))
}

// RegisterTimer1Type Pacing (X/Y) Fractional Timer The pacing timer produces TREQ assertions at a rate set by ((X/Y) * sys_clk). This equation is evaluated every sys_clk cycles and therefore can only generate TREQs at a rate of 1 per sys_clk (i.e. permanent TREQ) or less.
type RegisterTimer1Type uint32

func (r *RegisterTimer1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimer1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimer1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimer1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimer1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimer1FieldYShift = 0
	RegisterTimer1FieldYMask  = 0xffff
)

// GetY Pacing Timer Divisor. Specifies the Y value for the (X/Y) fractional timer.
func (r *RegisterTimer1Type) GetY() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer1FieldYMask) >> RegisterTimer1FieldYShift)
}

// SetY Pacing Timer Divisor. Specifies the Y value for the (X/Y) fractional timer.
func (r *RegisterTimer1Type) SetY(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer1FieldYMask)|(uint32(value)<<RegisterTimer1FieldYShift))
}

const (
	RegisterTimer1FieldXShift = 16
	RegisterTimer1FieldXMask  = 0xffff0000
)

// GetX Pacing Timer Dividend. Specifies the X value for the (X/Y) fractional timer.
func (r *RegisterTimer1Type) GetX() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer1FieldXMask) >> RegisterTimer1FieldXShift)
}

// SetX Pacing Timer Dividend. Specifies the X value for the (X/Y) fractional timer.
func (r *RegisterTimer1Type) SetX(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer1FieldXMask)|(uint32(value)<<RegisterTimer1FieldXShift))
}

// RegisterTimer2Type Pacing (X/Y) Fractional Timer The pacing timer produces TREQ assertions at a rate set by ((X/Y) * sys_clk). This equation is evaluated every sys_clk cycles and therefore can only generate TREQs at a rate of 1 per sys_clk (i.e. permanent TREQ) or less.
type RegisterTimer2Type uint32

func (r *RegisterTimer2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimer2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimer2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimer2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimer2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimer2FieldYShift = 0
	RegisterTimer2FieldYMask  = 0xffff
)

// GetY Pacing Timer Divisor. Specifies the Y value for the (X/Y) fractional timer.
func (r *RegisterTimer2Type) GetY() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer2FieldYMask) >> RegisterTimer2FieldYShift)
}

// SetY Pacing Timer Divisor. Specifies the Y value for the (X/Y) fractional timer.
func (r *RegisterTimer2Type) SetY(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer2FieldYMask)|(uint32(value)<<RegisterTimer2FieldYShift))
}

const (
	RegisterTimer2FieldXShift = 16
	RegisterTimer2FieldXMask  = 0xffff0000
)

// GetX Pacing Timer Dividend. Specifies the X value for the (X/Y) fractional timer.
func (r *RegisterTimer2Type) GetX() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer2FieldXMask) >> RegisterTimer2FieldXShift)
}

// SetX Pacing Timer Dividend. Specifies the X value for the (X/Y) fractional timer.
func (r *RegisterTimer2Type) SetX(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer2FieldXMask)|(uint32(value)<<RegisterTimer2FieldXShift))
}

// RegisterTimer3Type Pacing (X/Y) Fractional Timer The pacing timer produces TREQ assertions at a rate set by ((X/Y) * sys_clk). This equation is evaluated every sys_clk cycles and therefore can only generate TREQs at a rate of 1 per sys_clk (i.e. permanent TREQ) or less.
type RegisterTimer3Type uint32

func (r *RegisterTimer3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimer3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimer3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimer3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimer3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimer3FieldYShift = 0
	RegisterTimer3FieldYMask  = 0xffff
)

// GetY Pacing Timer Divisor. Specifies the Y value for the (X/Y) fractional timer.
func (r *RegisterTimer3Type) GetY() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer3FieldYMask) >> RegisterTimer3FieldYShift)
}

// SetY Pacing Timer Divisor. Specifies the Y value for the (X/Y) fractional timer.
func (r *RegisterTimer3Type) SetY(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer3FieldYMask)|(uint32(value)<<RegisterTimer3FieldYShift))
}

const (
	RegisterTimer3FieldXShift = 16
	RegisterTimer3FieldXMask  = 0xffff0000
)

// GetX Pacing Timer Dividend. Specifies the X value for the (X/Y) fractional timer.
func (r *RegisterTimer3Type) GetX() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer3FieldXMask) >> RegisterTimer3FieldXShift)
}

// SetX Pacing Timer Dividend. Specifies the X value for the (X/Y) fractional timer.
func (r *RegisterTimer3Type) SetX(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer3FieldXMask)|(uint32(value)<<RegisterTimer3FieldXShift))
}

// RegisterMultichantriggerType Trigger one or more channels simultaneously
type RegisterMultichantriggerType uint32

func (r *RegisterMultichantriggerType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMultichantriggerType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterMultichantriggerType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterMultichantriggerType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterMultichantriggerType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMultichantriggerFieldMultichantriggerShift = 0
	RegisterMultichantriggerFieldMultichantriggerMask  = 0xffff
)

// GetMultichantrigger Each bit in this register corresponds to a DMA channel. Writing a 1 to the relevant bit is the same as writing to that channel's trigger register; the channel will start if it is currently enabled and not already busy.
func (r *RegisterMultichantriggerType) GetMultichantrigger() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterMultichantriggerFieldMultichantriggerMask) >> RegisterMultichantriggerFieldMultichantriggerShift)
}

// ClearMultichantrigger Each bit in this register corresponds to a DMA channel. Writing a 1 to the relevant bit is the same as writing to that channel's trigger register; the channel will start if it is currently enabled and not already busy.
//
// ClearMultichantrigger clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterMultichantriggerType) ClearMultichantrigger(bits uint16) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterMultichantriggerFieldMultichantriggerShift) & RegisterMultichantriggerFieldMultichantriggerMask))
}

// RegisterSniffctrlType Sniffer Control
type RegisterSniffctrlType uint32

func (r *RegisterSniffctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSniffctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSniffctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSniffctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSniffctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSniffctrlFieldEnShift = 0
	RegisterSniffctrlFieldEnMask  = 0x1
)

// GetEn Enable sniffer
func (r *RegisterSniffctrlType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSniffctrlFieldEnMask) != 0
}

// SetEn Enable sniffer
func (r *RegisterSniffctrlType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSniffctrlFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSniffctrlFieldEnMask)
	}
}

const (
	RegisterSniffctrlFieldDmachShift = 1
	RegisterSniffctrlFieldDmachMask  = 0x1e
)

// GetDmach DMA channel for Sniffer to observe
func (r *RegisterSniffctrlType) GetDmach() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSniffctrlFieldDmachMask) >> RegisterSniffctrlFieldDmachShift)
}

// SetDmach DMA channel for Sniffer to observe
func (r *RegisterSniffctrlType) SetDmach(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSniffctrlFieldDmachMask)|(uint32(value)<<RegisterSniffctrlFieldDmachShift))
}

type RegisterSniffctrlFieldCalcEnumType uint8

const (
	// RegisterSniffctrlFieldCalcEnumCrc32 Calculate a CRC-32 (IEEE802.3 polynomial)
	RegisterSniffctrlFieldCalcEnumCrc32 RegisterSniffctrlFieldCalcEnumType = 0x0

	// RegisterSniffctrlFieldCalcEnumCrc32r Calculate a CRC-32 (IEEE802.3 polynomial) with bit reversed data
	RegisterSniffctrlFieldCalcEnumCrc32r RegisterSniffctrlFieldCalcEnumType = 0x1

	// RegisterSniffctrlFieldCalcEnumCrc16 Calculate a CRC-16-CCITT
	RegisterSniffctrlFieldCalcEnumCrc16 RegisterSniffctrlFieldCalcEnumType = 0x2

	// RegisterSniffctrlFieldCalcEnumCrc16r Calculate a CRC-16-CCITT with bit reversed data
	RegisterSniffctrlFieldCalcEnumCrc16r RegisterSniffctrlFieldCalcEnumType = 0x3

	// RegisterSniffctrlFieldCalcEnumEven XOR reduction over all data. == 1 if the total 1 population count is odd.
	RegisterSniffctrlFieldCalcEnumEven RegisterSniffctrlFieldCalcEnumType = 0xe

	// RegisterSniffctrlFieldCalcEnumSum Calculate a simple 32-bit checksum (addition with a 32 bit accumulator)
	RegisterSniffctrlFieldCalcEnumSum RegisterSniffctrlFieldCalcEnumType = 0xf

	RegisterSniffctrlFieldCalcShift = 5
	RegisterSniffctrlFieldCalcMask  = 0x1e0
)

func (r *RegisterSniffctrlType) GetCalc() RegisterSniffctrlFieldCalcEnumType {
	return RegisterSniffctrlFieldCalcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSniffctrlFieldCalcMask) >> RegisterSniffctrlFieldCalcShift)
}

func (r *RegisterSniffctrlType) SetCalc(value RegisterSniffctrlFieldCalcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSniffctrlFieldCalcMask)|(uint32(value)<<RegisterSniffctrlFieldCalcShift))
}

const (
	RegisterSniffctrlFieldBswapShift = 9
	RegisterSniffctrlFieldBswapMask  = 0x200
)

// GetBswap Locally perform a byte reverse on the sniffed data, before feeding into checksum. Note that the sniff hardware is downstream of the DMA channel byteswap performed in the read master: if channel CTRL_BSWAP and SNIFF_CTRL_BSWAP are both enabled, their effects cancel from the sniffer's point of view.
func (r *RegisterSniffctrlType) GetBswap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSniffctrlFieldBswapMask) != 0
}

// SetBswap Locally perform a byte reverse on the sniffed data, before feeding into checksum. Note that the sniff hardware is downstream of the DMA channel byteswap performed in the read master: if channel CTRL_BSWAP and SNIFF_CTRL_BSWAP are both enabled, their effects cancel from the sniffer's point of view.
func (r *RegisterSniffctrlType) SetBswap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSniffctrlFieldBswapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSniffctrlFieldBswapMask)
	}
}

const (
	RegisterSniffctrlFieldOutrevShift = 10
	RegisterSniffctrlFieldOutrevMask  = 0x400
)

// GetOutrev If set, the result appears bit-reversed when read. This does not affect the way the checksum is calculated; the result is transformed on-the-fly between the result register and the bus.
func (r *RegisterSniffctrlType) GetOutrev() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSniffctrlFieldOutrevMask) != 0
}

// SetOutrev If set, the result appears bit-reversed when read. This does not affect the way the checksum is calculated; the result is transformed on-the-fly between the result register and the bus.
func (r *RegisterSniffctrlType) SetOutrev(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSniffctrlFieldOutrevMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSniffctrlFieldOutrevMask)
	}
}

const (
	RegisterSniffctrlFieldOutinvShift = 11
	RegisterSniffctrlFieldOutinvMask  = 0x800
)

// GetOutinv If set, the result appears inverted (bitwise complement) when read. This does not affect the way the checksum is calculated; the result is transformed on-the-fly between the result register and the bus.
func (r *RegisterSniffctrlType) GetOutinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSniffctrlFieldOutinvMask) != 0
}

// SetOutinv If set, the result appears inverted (bitwise complement) when read. This does not affect the way the checksum is calculated; the result is transformed on-the-fly between the result register and the bus.
func (r *RegisterSniffctrlType) SetOutinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSniffctrlFieldOutinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSniffctrlFieldOutinvMask)
	}
}

// RegisterSniffdataType Data accumulator for sniff hardware
type RegisterSniffdataType uint32

func (r *RegisterSniffdataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSniffdataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSniffdataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSniffdataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSniffdataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSniffdataFieldSniffdataShift = 0
	RegisterSniffdataFieldSniffdataMask  = 0xffffffff
)

// GetSniffdata Write an initial seed value here before starting a DMA transfer on the channel indicated by SNIFF_CTRL_DMACH. The hardware will update this register each time it observes a read from the indicated channel. Once the channel completes, the final result can be read from this register.
func (r *RegisterSniffdataType) GetSniffdata() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSniffdataFieldSniffdataMask) >> RegisterSniffdataFieldSniffdataShift)
}

// SetSniffdata Write an initial seed value here before starting a DMA transfer on the channel indicated by SNIFF_CTRL_DMACH. The hardware will update this register each time it observes a read from the indicated channel. Once the channel completes, the final result can be read from this register.
func (r *RegisterSniffdataType) SetSniffdata(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSniffdataFieldSniffdataMask)|(uint32(value)<<RegisterSniffdataFieldSniffdataShift))
}

// RegisterFifolevelsType Debug RAF, WAF, TDF levels
type RegisterFifolevelsType uint32

func (r *RegisterFifolevelsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFifolevelsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFifolevelsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFifolevelsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFifolevelsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFifolevelsFieldTdflvlShift = 0
	RegisterFifolevelsFieldTdflvlMask  = 0xff
)

// GetTdflvl Current Transfer-Data-FIFO fill level
func (r *RegisterFifolevelsType) GetTdflvl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFifolevelsFieldTdflvlMask) >> RegisterFifolevelsFieldTdflvlShift)
}

const (
	RegisterFifolevelsFieldWaflvlShift = 8
	RegisterFifolevelsFieldWaflvlMask  = 0xff00
)

// GetWaflvl Current Write-Address-FIFO fill level
func (r *RegisterFifolevelsType) GetWaflvl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFifolevelsFieldWaflvlMask) >> RegisterFifolevelsFieldWaflvlShift)
}

const (
	RegisterFifolevelsFieldRaflvlShift = 16
	RegisterFifolevelsFieldRaflvlMask  = 0xff0000
)

// GetRaflvl Current Read-Address-FIFO fill level
func (r *RegisterFifolevelsType) GetRaflvl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFifolevelsFieldRaflvlMask) >> RegisterFifolevelsFieldRaflvlShift)
}

// RegisterChanabortType Abort an in-progress transfer sequence on one or more channels
type RegisterChanabortType uint32

func (r *RegisterChanabortType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChanabortType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterChanabortType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterChanabortType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterChanabortType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterChanabortFieldChanabortShift = 0
	RegisterChanabortFieldChanabortMask  = 0xffff
)

// GetChanabort Each bit corresponds to a channel. Writing a 1 aborts whatever transfer sequence is in progress on that channel. The bit will remain high until any in-flight transfers have been flushed through the address and data FIFOs. After writing, this register must be polled until it returns all-zero. Until this point, it is unsafe to restart the channel.
func (r *RegisterChanabortType) GetChanabort() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChanabortFieldChanabortMask) >> RegisterChanabortFieldChanabortShift)
}

// ClearChanabort Each bit corresponds to a channel. Writing a 1 aborts whatever transfer sequence is in progress on that channel. The bit will remain high until any in-flight transfers have been flushed through the address and data FIFOs. After writing, this register must be polled until it returns all-zero. Until this point, it is unsafe to restart the channel.
//
// ClearChanabort clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterChanabortType) ClearChanabort(bits uint16) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterChanabortFieldChanabortShift) & RegisterChanabortFieldChanabortMask))
}

// RegisterNchannelsType The number of channels this DMA instance is equipped with. This DMA supports up to 16 hardware channels, but can be configured with as few as one, to minimise silicon area.
type RegisterNchannelsType uint32

func (r *RegisterNchannelsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNchannelsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNchannelsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNchannelsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNchannelsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNchannelsFieldNchannelsShift = 0
	RegisterNchannelsFieldNchannelsMask  = 0x1f
)

func (r *RegisterNchannelsType) GetNchannels() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNchannelsFieldNchannelsMask) >> RegisterNchannelsFieldNchannelsShift)
}

// RegisterCh0dbgctdreqType Read: get channel DREQ counter (i.e. how many accesses the DMA expects it can perform on the peripheral without overflow/underflow. Write any value: clears the counter, and cause channel to re-initiate DREQ handshake.
type RegisterCh0dbgctdreqType uint32

func (r *RegisterCh0dbgctdreqType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh0dbgctdreqType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCh0dbgctdreqType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCh0dbgctdreqType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterCh0dbgctdreqType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh0dbgctdreqFieldCh0dbgctdreqShift = 0
	RegisterCh0dbgctdreqFieldCh0dbgctdreqMask  = 0x3f
)

func (r *RegisterCh0dbgctdreqType) GetCh0dbgctdreq() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh0dbgctdreqFieldCh0dbgctdreqMask) >> RegisterCh0dbgctdreqFieldCh0dbgctdreqShift)
}

// ClearCh0dbgctdreq clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterCh0dbgctdreqType) ClearCh0dbgctdreq(bits uint8) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterCh0dbgctdreqFieldCh0dbgctdreqShift) & RegisterCh0dbgctdreqFieldCh0dbgctdreqMask))
}

// RegisterCh0dbgtcrType Read to get channel TRANS_COUNT reload value, i.e. the length of the next transfer
type RegisterCh0dbgtcrType uint32

func (r *RegisterCh0dbgtcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh0dbgtcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh0dbgtcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh0dbgtcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh0dbgtcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh0dbgtcrFieldCh0dbgtcrShift = 0
	RegisterCh0dbgtcrFieldCh0dbgtcrMask  = 0xffffffff
)

func (r *RegisterCh0dbgtcrType) GetCh0dbgtcr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh0dbgtcrFieldCh0dbgtcrMask) >> RegisterCh0dbgtcrFieldCh0dbgtcrShift)
}

// RegisterCh1dbgctdreqType Read: get channel DREQ counter (i.e. how many accesses the DMA expects it can perform on the peripheral without overflow/underflow. Write any value: clears the counter, and cause channel to re-initiate DREQ handshake.
type RegisterCh1dbgctdreqType uint32

func (r *RegisterCh1dbgctdreqType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh1dbgctdreqType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCh1dbgctdreqType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCh1dbgctdreqType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterCh1dbgctdreqType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh1dbgctdreqFieldCh1dbgctdreqShift = 0
	RegisterCh1dbgctdreqFieldCh1dbgctdreqMask  = 0x3f
)

func (r *RegisterCh1dbgctdreqType) GetCh1dbgctdreq() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh1dbgctdreqFieldCh1dbgctdreqMask) >> RegisterCh1dbgctdreqFieldCh1dbgctdreqShift)
}

// ClearCh1dbgctdreq clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterCh1dbgctdreqType) ClearCh1dbgctdreq(bits uint8) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterCh1dbgctdreqFieldCh1dbgctdreqShift) & RegisterCh1dbgctdreqFieldCh1dbgctdreqMask))
}

// RegisterCh1dbgtcrType Read to get channel TRANS_COUNT reload value, i.e. the length of the next transfer
type RegisterCh1dbgtcrType uint32

func (r *RegisterCh1dbgtcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh1dbgtcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh1dbgtcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh1dbgtcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh1dbgtcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh1dbgtcrFieldCh1dbgtcrShift = 0
	RegisterCh1dbgtcrFieldCh1dbgtcrMask  = 0xffffffff
)

func (r *RegisterCh1dbgtcrType) GetCh1dbgtcr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh1dbgtcrFieldCh1dbgtcrMask) >> RegisterCh1dbgtcrFieldCh1dbgtcrShift)
}

// RegisterCh2dbgctdreqType Read: get channel DREQ counter (i.e. how many accesses the DMA expects it can perform on the peripheral without overflow/underflow. Write any value: clears the counter, and cause channel to re-initiate DREQ handshake.
type RegisterCh2dbgctdreqType uint32

func (r *RegisterCh2dbgctdreqType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh2dbgctdreqType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCh2dbgctdreqType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCh2dbgctdreqType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterCh2dbgctdreqType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh2dbgctdreqFieldCh2dbgctdreqShift = 0
	RegisterCh2dbgctdreqFieldCh2dbgctdreqMask  = 0x3f
)

func (r *RegisterCh2dbgctdreqType) GetCh2dbgctdreq() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh2dbgctdreqFieldCh2dbgctdreqMask) >> RegisterCh2dbgctdreqFieldCh2dbgctdreqShift)
}

// ClearCh2dbgctdreq clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterCh2dbgctdreqType) ClearCh2dbgctdreq(bits uint8) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterCh2dbgctdreqFieldCh2dbgctdreqShift) & RegisterCh2dbgctdreqFieldCh2dbgctdreqMask))
}

// RegisterCh2dbgtcrType Read to get channel TRANS_COUNT reload value, i.e. the length of the next transfer
type RegisterCh2dbgtcrType uint32

func (r *RegisterCh2dbgtcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh2dbgtcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh2dbgtcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh2dbgtcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh2dbgtcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh2dbgtcrFieldCh2dbgtcrShift = 0
	RegisterCh2dbgtcrFieldCh2dbgtcrMask  = 0xffffffff
)

func (r *RegisterCh2dbgtcrType) GetCh2dbgtcr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh2dbgtcrFieldCh2dbgtcrMask) >> RegisterCh2dbgtcrFieldCh2dbgtcrShift)
}

// RegisterCh3dbgctdreqType Read: get channel DREQ counter (i.e. how many accesses the DMA expects it can perform on the peripheral without overflow/underflow. Write any value: clears the counter, and cause channel to re-initiate DREQ handshake.
type RegisterCh3dbgctdreqType uint32

func (r *RegisterCh3dbgctdreqType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh3dbgctdreqType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCh3dbgctdreqType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCh3dbgctdreqType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterCh3dbgctdreqType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh3dbgctdreqFieldCh3dbgctdreqShift = 0
	RegisterCh3dbgctdreqFieldCh3dbgctdreqMask  = 0x3f
)

func (r *RegisterCh3dbgctdreqType) GetCh3dbgctdreq() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh3dbgctdreqFieldCh3dbgctdreqMask) >> RegisterCh3dbgctdreqFieldCh3dbgctdreqShift)
}

// ClearCh3dbgctdreq clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterCh3dbgctdreqType) ClearCh3dbgctdreq(bits uint8) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterCh3dbgctdreqFieldCh3dbgctdreqShift) & RegisterCh3dbgctdreqFieldCh3dbgctdreqMask))
}

// RegisterCh3dbgtcrType Read to get channel TRANS_COUNT reload value, i.e. the length of the next transfer
type RegisterCh3dbgtcrType uint32

func (r *RegisterCh3dbgtcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh3dbgtcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh3dbgtcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh3dbgtcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh3dbgtcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh3dbgtcrFieldCh3dbgtcrShift = 0
	RegisterCh3dbgtcrFieldCh3dbgtcrMask  = 0xffffffff
)

func (r *RegisterCh3dbgtcrType) GetCh3dbgtcr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh3dbgtcrFieldCh3dbgtcrMask) >> RegisterCh3dbgtcrFieldCh3dbgtcrShift)
}

// RegisterCh4dbgctdreqType Read: get channel DREQ counter (i.e. how many accesses the DMA expects it can perform on the peripheral without overflow/underflow. Write any value: clears the counter, and cause channel to re-initiate DREQ handshake.
type RegisterCh4dbgctdreqType uint32

func (r *RegisterCh4dbgctdreqType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh4dbgctdreqType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCh4dbgctdreqType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCh4dbgctdreqType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterCh4dbgctdreqType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh4dbgctdreqFieldCh4dbgctdreqShift = 0
	RegisterCh4dbgctdreqFieldCh4dbgctdreqMask  = 0x3f
)

func (r *RegisterCh4dbgctdreqType) GetCh4dbgctdreq() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh4dbgctdreqFieldCh4dbgctdreqMask) >> RegisterCh4dbgctdreqFieldCh4dbgctdreqShift)
}

// ClearCh4dbgctdreq clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterCh4dbgctdreqType) ClearCh4dbgctdreq(bits uint8) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterCh4dbgctdreqFieldCh4dbgctdreqShift) & RegisterCh4dbgctdreqFieldCh4dbgctdreqMask))
}

// RegisterCh4dbgtcrType Read to get channel TRANS_COUNT reload value, i.e. the length of the next transfer
type RegisterCh4dbgtcrType uint32

func (r *RegisterCh4dbgtcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh4dbgtcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh4dbgtcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh4dbgtcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh4dbgtcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh4dbgtcrFieldCh4dbgtcrShift = 0
	RegisterCh4dbgtcrFieldCh4dbgtcrMask  = 0xffffffff
)

func (r *RegisterCh4dbgtcrType) GetCh4dbgtcr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh4dbgtcrFieldCh4dbgtcrMask) >> RegisterCh4dbgtcrFieldCh4dbgtcrShift)
}

// RegisterCh5dbgctdreqType Read: get channel DREQ counter (i.e. how many accesses the DMA expects it can perform on the peripheral without overflow/underflow. Write any value: clears the counter, and cause channel to re-initiate DREQ handshake.
type RegisterCh5dbgctdreqType uint32

func (r *RegisterCh5dbgctdreqType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh5dbgctdreqType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCh5dbgctdreqType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCh5dbgctdreqType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterCh5dbgctdreqType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh5dbgctdreqFieldCh5dbgctdreqShift = 0
	RegisterCh5dbgctdreqFieldCh5dbgctdreqMask  = 0x3f
)

func (r *RegisterCh5dbgctdreqType) GetCh5dbgctdreq() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh5dbgctdreqFieldCh5dbgctdreqMask) >> RegisterCh5dbgctdreqFieldCh5dbgctdreqShift)
}

// ClearCh5dbgctdreq clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterCh5dbgctdreqType) ClearCh5dbgctdreq(bits uint8) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterCh5dbgctdreqFieldCh5dbgctdreqShift) & RegisterCh5dbgctdreqFieldCh5dbgctdreqMask))
}

// RegisterCh5dbgtcrType Read to get channel TRANS_COUNT reload value, i.e. the length of the next transfer
type RegisterCh5dbgtcrType uint32

func (r *RegisterCh5dbgtcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh5dbgtcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh5dbgtcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh5dbgtcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh5dbgtcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh5dbgtcrFieldCh5dbgtcrShift = 0
	RegisterCh5dbgtcrFieldCh5dbgtcrMask  = 0xffffffff
)

func (r *RegisterCh5dbgtcrType) GetCh5dbgtcr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh5dbgtcrFieldCh5dbgtcrMask) >> RegisterCh5dbgtcrFieldCh5dbgtcrShift)
}

// RegisterCh6dbgctdreqType Read: get channel DREQ counter (i.e. how many accesses the DMA expects it can perform on the peripheral without overflow/underflow. Write any value: clears the counter, and cause channel to re-initiate DREQ handshake.
type RegisterCh6dbgctdreqType uint32

func (r *RegisterCh6dbgctdreqType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh6dbgctdreqType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCh6dbgctdreqType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCh6dbgctdreqType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterCh6dbgctdreqType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh6dbgctdreqFieldCh6dbgctdreqShift = 0
	RegisterCh6dbgctdreqFieldCh6dbgctdreqMask  = 0x3f
)

func (r *RegisterCh6dbgctdreqType) GetCh6dbgctdreq() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh6dbgctdreqFieldCh6dbgctdreqMask) >> RegisterCh6dbgctdreqFieldCh6dbgctdreqShift)
}

// ClearCh6dbgctdreq clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterCh6dbgctdreqType) ClearCh6dbgctdreq(bits uint8) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterCh6dbgctdreqFieldCh6dbgctdreqShift) & RegisterCh6dbgctdreqFieldCh6dbgctdreqMask))
}

// RegisterCh6dbgtcrType Read to get channel TRANS_COUNT reload value, i.e. the length of the next transfer
type RegisterCh6dbgtcrType uint32

func (r *RegisterCh6dbgtcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh6dbgtcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh6dbgtcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh6dbgtcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh6dbgtcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh6dbgtcrFieldCh6dbgtcrShift = 0
	RegisterCh6dbgtcrFieldCh6dbgtcrMask  = 0xffffffff
)

func (r *RegisterCh6dbgtcrType) GetCh6dbgtcr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh6dbgtcrFieldCh6dbgtcrMask) >> RegisterCh6dbgtcrFieldCh6dbgtcrShift)
}

// RegisterCh7dbgctdreqType Read: get channel DREQ counter (i.e. how many accesses the DMA expects it can perform on the peripheral without overflow/underflow. Write any value: clears the counter, and cause channel to re-initiate DREQ handshake.
type RegisterCh7dbgctdreqType uint32

func (r *RegisterCh7dbgctdreqType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh7dbgctdreqType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCh7dbgctdreqType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCh7dbgctdreqType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterCh7dbgctdreqType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh7dbgctdreqFieldCh7dbgctdreqShift = 0
	RegisterCh7dbgctdreqFieldCh7dbgctdreqMask  = 0x3f
)

func (r *RegisterCh7dbgctdreqType) GetCh7dbgctdreq() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh7dbgctdreqFieldCh7dbgctdreqMask) >> RegisterCh7dbgctdreqFieldCh7dbgctdreqShift)
}

// ClearCh7dbgctdreq clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterCh7dbgctdreqType) ClearCh7dbgctdreq(bits uint8) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterCh7dbgctdreqFieldCh7dbgctdreqShift) & RegisterCh7dbgctdreqFieldCh7dbgctdreqMask))
}

// RegisterCh7dbgtcrType Read to get channel TRANS_COUNT reload value, i.e. the length of the next transfer
type RegisterCh7dbgtcrType uint32

func (r *RegisterCh7dbgtcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh7dbgtcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh7dbgtcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh7dbgtcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh7dbgtcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh7dbgtcrFieldCh7dbgtcrShift = 0
	RegisterCh7dbgtcrFieldCh7dbgtcrMask  = 0xffffffff
)

func (r *RegisterCh7dbgtcrType) GetCh7dbgtcr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh7dbgtcrFieldCh7dbgtcrMask) >> RegisterCh7dbgtcrFieldCh7dbgtcrShift)
}

// RegisterCh8dbgctdreqType Read: get channel DREQ counter (i.e. how many accesses the DMA expects it can perform on the peripheral without overflow/underflow. Write any value: clears the counter, and cause channel to re-initiate DREQ handshake.
type RegisterCh8dbgctdreqType uint32

func (r *RegisterCh8dbgctdreqType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh8dbgctdreqType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCh8dbgctdreqType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCh8dbgctdreqType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterCh8dbgctdreqType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh8dbgctdreqFieldCh8dbgctdreqShift = 0
	RegisterCh8dbgctdreqFieldCh8dbgctdreqMask  = 0x3f
)

func (r *RegisterCh8dbgctdreqType) GetCh8dbgctdreq() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh8dbgctdreqFieldCh8dbgctdreqMask) >> RegisterCh8dbgctdreqFieldCh8dbgctdreqShift)
}

// ClearCh8dbgctdreq clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterCh8dbgctdreqType) ClearCh8dbgctdreq(bits uint8) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterCh8dbgctdreqFieldCh8dbgctdreqShift) & RegisterCh8dbgctdreqFieldCh8dbgctdreqMask))
}

// RegisterCh8dbgtcrType Read to get channel TRANS_COUNT reload value, i.e. the length of the next transfer
type RegisterCh8dbgtcrType uint32

func (r *RegisterCh8dbgtcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh8dbgtcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh8dbgtcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh8dbgtcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh8dbgtcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh8dbgtcrFieldCh8dbgtcrShift = 0
	RegisterCh8dbgtcrFieldCh8dbgtcrMask  = 0xffffffff
)

func (r *RegisterCh8dbgtcrType) GetCh8dbgtcr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh8dbgtcrFieldCh8dbgtcrMask) >> RegisterCh8dbgtcrFieldCh8dbgtcrShift)
}

// RegisterCh9dbgctdreqType Read: get channel DREQ counter (i.e. how many accesses the DMA expects it can perform on the peripheral without overflow/underflow. Write any value: clears the counter, and cause channel to re-initiate DREQ handshake.
type RegisterCh9dbgctdreqType uint32

func (r *RegisterCh9dbgctdreqType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh9dbgctdreqType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCh9dbgctdreqType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCh9dbgctdreqType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterCh9dbgctdreqType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh9dbgctdreqFieldCh9dbgctdreqShift = 0
	RegisterCh9dbgctdreqFieldCh9dbgctdreqMask  = 0x3f
)

func (r *RegisterCh9dbgctdreqType) GetCh9dbgctdreq() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh9dbgctdreqFieldCh9dbgctdreqMask) >> RegisterCh9dbgctdreqFieldCh9dbgctdreqShift)
}

// ClearCh9dbgctdreq clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterCh9dbgctdreqType) ClearCh9dbgctdreq(bits uint8) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterCh9dbgctdreqFieldCh9dbgctdreqShift) & RegisterCh9dbgctdreqFieldCh9dbgctdreqMask))
}

// RegisterCh9dbgtcrType Read to get channel TRANS_COUNT reload value, i.e. the length of the next transfer
type RegisterCh9dbgtcrType uint32

func (r *RegisterCh9dbgtcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh9dbgtcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh9dbgtcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh9dbgtcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh9dbgtcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh9dbgtcrFieldCh9dbgtcrShift = 0
	RegisterCh9dbgtcrFieldCh9dbgtcrMask  = 0xffffffff
)

func (r *RegisterCh9dbgtcrType) GetCh9dbgtcr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh9dbgtcrFieldCh9dbgtcrMask) >> RegisterCh9dbgtcrFieldCh9dbgtcrShift)
}

// RegisterCh10dbgctdreqType Read: get channel DREQ counter (i.e. how many accesses the DMA expects it can perform on the peripheral without overflow/underflow. Write any value: clears the counter, and cause channel to re-initiate DREQ handshake.
type RegisterCh10dbgctdreqType uint32

func (r *RegisterCh10dbgctdreqType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh10dbgctdreqType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCh10dbgctdreqType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCh10dbgctdreqType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterCh10dbgctdreqType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh10dbgctdreqFieldCh10dbgctdreqShift = 0
	RegisterCh10dbgctdreqFieldCh10dbgctdreqMask  = 0x3f
)

func (r *RegisterCh10dbgctdreqType) GetCh10dbgctdreq() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh10dbgctdreqFieldCh10dbgctdreqMask) >> RegisterCh10dbgctdreqFieldCh10dbgctdreqShift)
}

// ClearCh10dbgctdreq clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterCh10dbgctdreqType) ClearCh10dbgctdreq(bits uint8) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterCh10dbgctdreqFieldCh10dbgctdreqShift) & RegisterCh10dbgctdreqFieldCh10dbgctdreqMask))
}

// RegisterCh10dbgtcrType Read to get channel TRANS_COUNT reload value, i.e. the length of the next transfer
type RegisterCh10dbgtcrType uint32

func (r *RegisterCh10dbgtcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh10dbgtcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh10dbgtcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh10dbgtcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh10dbgtcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh10dbgtcrFieldCh10dbgtcrShift = 0
	RegisterCh10dbgtcrFieldCh10dbgtcrMask  = 0xffffffff
)

func (r *RegisterCh10dbgtcrType) GetCh10dbgtcr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh10dbgtcrFieldCh10dbgtcrMask) >> RegisterCh10dbgtcrFieldCh10dbgtcrShift)
}

// RegisterCh11dbgctdreqType Read: get channel DREQ counter (i.e. how many accesses the DMA expects it can perform on the peripheral without overflow/underflow. Write any value: clears the counter, and cause channel to re-initiate DREQ handshake.
type RegisterCh11dbgctdreqType uint32

func (r *RegisterCh11dbgctdreqType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh11dbgctdreqType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCh11dbgctdreqType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCh11dbgctdreqType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterCh11dbgctdreqType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh11dbgctdreqFieldCh11dbgctdreqShift = 0
	RegisterCh11dbgctdreqFieldCh11dbgctdreqMask  = 0x3f
)

func (r *RegisterCh11dbgctdreqType) GetCh11dbgctdreq() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh11dbgctdreqFieldCh11dbgctdreqMask) >> RegisterCh11dbgctdreqFieldCh11dbgctdreqShift)
}

// ClearCh11dbgctdreq clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterCh11dbgctdreqType) ClearCh11dbgctdreq(bits uint8) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterCh11dbgctdreqFieldCh11dbgctdreqShift) & RegisterCh11dbgctdreqFieldCh11dbgctdreqMask))
}

// RegisterCh11dbgtcrType Read to get channel TRANS_COUNT reload value, i.e. the length of the next transfer
type RegisterCh11dbgtcrType uint32

func (r *RegisterCh11dbgtcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh11dbgtcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh11dbgtcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh11dbgtcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh11dbgtcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh11dbgtcrFieldCh11dbgtcrShift = 0
	RegisterCh11dbgtcrFieldCh11dbgtcrMask  = 0xffffffff
)

func (r *RegisterCh11dbgtcrType) GetCh11dbgtcr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh11dbgtcrFieldCh11dbgtcrMask) >> RegisterCh11dbgtcrFieldCh11dbgtcrShift)
}
