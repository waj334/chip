//go:build rp2350 || rp2350_riscv

package pio0

import (
	"unsafe"
	"volatile"
)

var (
	Pio0 = (*_pio0)(unsafe.Pointer(uintptr(0x50200000)))
	Pio1 = (*_pio0)(unsafe.Pointer(uintptr(0x50300000)))
	Pio2 = (*_pio0)(unsafe.Pointer(uintptr(0x50400000)))

	Instances = [3]*_pio0{
		Pio0,
		Pio1,
		Pio2,
	}
)

type _pio0 struct {
	Ctrl            RegisterCtrlType
	Fstat           RegisterFstatType
	Fdebug          RegisterFdebugType
	Flevel          RegisterFlevelType
	Txf0            RegisterTxf0Type
	Txf1            RegisterTxf1Type
	Txf2            RegisterTxf2Type
	Txf3            RegisterTxf3Type
	Rxf0            RegisterRxf0Type
	Rxf1            RegisterRxf1Type
	Rxf2            RegisterRxf2Type
	Rxf3            RegisterRxf3Type
	Irq             RegisterIrqType
	Irqforce        RegisterIrqforceType
	Inputsyncbypass RegisterInputsyncbypassType
	Dbgpadout       RegisterDbgpadoutType
	Dbgpadoe        RegisterDbgpadoeType
	Dbgcfginfo      RegisterDbgcfginfoType
	Instrmem0       RegisterInstrmem0Type
	Instrmem1       RegisterInstrmem1Type
	Instrmem2       RegisterInstrmem2Type
	Instrmem3       RegisterInstrmem3Type
	Instrmem4       RegisterInstrmem4Type
	Instrmem5       RegisterInstrmem5Type
	Instrmem6       RegisterInstrmem6Type
	Instrmem7       RegisterInstrmem7Type
	Instrmem8       RegisterInstrmem8Type
	Instrmem9       RegisterInstrmem9Type
	Instrmem10      RegisterInstrmem10Type
	Instrmem11      RegisterInstrmem11Type
	Instrmem12      RegisterInstrmem12Type
	Instrmem13      RegisterInstrmem13Type
	Instrmem14      RegisterInstrmem14Type
	Instrmem15      RegisterInstrmem15Type
	Instrmem16      RegisterInstrmem16Type
	Instrmem17      RegisterInstrmem17Type
	Instrmem18      RegisterInstrmem18Type
	Instrmem19      RegisterInstrmem19Type
	Instrmem20      RegisterInstrmem20Type
	Instrmem21      RegisterInstrmem21Type
	Instrmem22      RegisterInstrmem22Type
	Instrmem23      RegisterInstrmem23Type
	Instrmem24      RegisterInstrmem24Type
	Instrmem25      RegisterInstrmem25Type
	Instrmem26      RegisterInstrmem26Type
	Instrmem27      RegisterInstrmem27Type
	Instrmem28      RegisterInstrmem28Type
	Instrmem29      RegisterInstrmem29Type
	Instrmem30      RegisterInstrmem30Type
	Instrmem31      RegisterInstrmem31Type
	Sm0clkdiv       RegisterSm0clkdivType
	Sm0execctrl     RegisterSm0execctrlType
	Sm0shiftctrl    RegisterSm0shiftctrlType
	Sm0addr         RegisterSm0addrType
	Sm0instr        RegisterSm0instrType
	Sm0pinctrl      RegisterSm0pinctrlType
	Sm1clkdiv       RegisterSm1clkdivType
	Sm1execctrl     RegisterSm1execctrlType
	Sm1shiftctrl    RegisterSm1shiftctrlType
	Sm1addr         RegisterSm1addrType
	Sm1instr        RegisterSm1instrType
	Sm1pinctrl      RegisterSm1pinctrlType
	Sm2clkdiv       RegisterSm2clkdivType
	Sm2execctrl     RegisterSm2execctrlType
	Sm2shiftctrl    RegisterSm2shiftctrlType
	Sm2addr         RegisterSm2addrType
	Sm2instr        RegisterSm2instrType
	Sm2pinctrl      RegisterSm2pinctrlType
	Sm3clkdiv       RegisterSm3clkdivType
	Sm3execctrl     RegisterSm3execctrlType
	Sm3shiftctrl    RegisterSm3shiftctrlType
	Sm3addr         RegisterSm3addrType
	Sm3instr        RegisterSm3instrType
	Sm3pinctrl      RegisterSm3pinctrlType
	Rxf0putget0     RegisterRxf0putget0Type
	Rxf0putget1     RegisterRxf0putget1Type
	Rxf0putget2     RegisterRxf0putget2Type
	Rxf0putget3     RegisterRxf0putget3Type
	Rxf1putget0     RegisterRxf1putget0Type
	Rxf1putget1     RegisterRxf1putget1Type
	Rxf1putget2     RegisterRxf1putget2Type
	Rxf1putget3     RegisterRxf1putget3Type
	Rxf2putget0     RegisterRxf2putget0Type
	Rxf2putget1     RegisterRxf2putget1Type
	Rxf2putget2     RegisterRxf2putget2Type
	Rxf2putget3     RegisterRxf2putget3Type
	Rxf3putget0     RegisterRxf3putget0Type
	Rxf3putget1     RegisterRxf3putget1Type
	Rxf3putget2     RegisterRxf3putget2Type
	Rxf3putget3     RegisterRxf3putget3Type
	Gpiobase        RegisterGpiobaseType
	Intr            RegisterIntrType
	Irq0inte        RegisterIrq0inteType
	Irq0intf        RegisterIrq0intfType
	Irq0ints        RegisterIrq0intsType
	Irq1inte        RegisterIrq1inteType
	Irq1intf        RegisterIrq1intfType
	Irq1ints        RegisterIrq1intsType
}

// RegisterCtrlType PIO control register
type RegisterCtrlType uint32

func (r *RegisterCtrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCtrlType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCtrlType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf)&^mask)
}

func (r *RegisterCtrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrlFieldSmenableShift = 0
	RegisterCtrlFieldSmenableMask  = 0xf
)

// GetSmenable Enable/disable each of the four state machines by writing 1/0 to each of these four bits. When disabled, a state machine will cease executing instructions, except those written directly to SMx_INSTR by the system. Multiple bits can be set/cleared at once to run/halt multiple state machines simultaneously.
func (r *RegisterCtrlType) GetSmenable() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSmenableMask) >> RegisterCtrlFieldSmenableShift)
}

// SetSmenable Enable/disable each of the four state machines by writing 1/0 to each of these four bits. When disabled, a state machine will cease executing instructions, except those written directly to SMx_INSTR by the system. Multiple bits can be set/cleared at once to run/halt multiple state machines simultaneously.
func (r *RegisterCtrlType) SetSmenable(value uint8) {
	volatile.StoreUint32((*uint32)(r), (uint32(value) << RegisterCtrlFieldSmenableShift))
}

const (
	RegisterCtrlFieldSmrestartShift = 4
	RegisterCtrlFieldSmrestartMask  = 0xf0
)

// GetSmrestart Write 1 to instantly clear internal SM state which may be otherwise difficult to access and will affect future execution. Specifically, the following are cleared: input and output shift counters; the contents of the input shift register; the delay counter; the waiting-on-IRQ state; any stalled instruction written to SMx_INSTR or run by OUT/MOV EXEC; any pin write left asserted due to OUT_STICKY. The contents of the output shift register and the X/Y scratch registers are not affected.
func (r *RegisterCtrlType) GetSmrestart() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSmrestartMask) >> RegisterCtrlFieldSmrestartShift)
}

// SetSmrestart Write 1 to instantly clear internal SM state which may be otherwise difficult to access and will affect future execution. Specifically, the following are cleared: input and output shift counters; the contents of the input shift register; the delay counter; the waiting-on-IRQ state; any stalled instruction written to SMx_INSTR or run by OUT/MOV EXEC; any pin write left asserted due to OUT_STICKY. The contents of the output shift register and the X/Y scratch registers are not affected.
//
// SetSmrestart sets the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterCtrlType) SetSmrestart(bits uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf)|((uint32(bits)<<RegisterCtrlFieldSmrestartShift)&RegisterCtrlFieldSmrestartMask))
}

const (
	RegisterCtrlFieldClkdivrestartShift = 8
	RegisterCtrlFieldClkdivrestartMask  = 0xf00
)

// GetClkdivrestart Restart a state machine's clock divider from an initial phase of 0. Clock dividers are free-running, so once started, their output (including fractional jitter) is completely determined by the integer/fractional divisor configured in SMx_CLKDIV. This means that, if multiple clock dividers with the same divisor are restarted simultaneously, by writing multiple 1 bits to this field, the execution clocks of those state machines will run in precise lockstep. Note that setting/clearing SM_ENABLE does not stop the clock divider from running, so once multiple state machines' clocks are synchronised, it is safe to disable/reenable a state machine, whilst keeping the clock dividers in sync. Note also that CLKDIV_RESTART can be written to whilst the state machine is running, and this is useful to resynchronise clock dividers after the divisors (SMx_CLKDIV) have been changed on-the-fly.
func (r *RegisterCtrlType) GetClkdivrestart() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldClkdivrestartMask) >> RegisterCtrlFieldClkdivrestartShift)
}

// SetClkdivrestart Restart a state machine's clock divider from an initial phase of 0. Clock dividers are free-running, so once started, their output (including fractional jitter) is completely determined by the integer/fractional divisor configured in SMx_CLKDIV. This means that, if multiple clock dividers with the same divisor are restarted simultaneously, by writing multiple 1 bits to this field, the execution clocks of those state machines will run in precise lockstep. Note that setting/clearing SM_ENABLE does not stop the clock divider from running, so once multiple state machines' clocks are synchronised, it is safe to disable/reenable a state machine, whilst keeping the clock dividers in sync. Note also that CLKDIV_RESTART can be written to whilst the state machine is running, and this is useful to resynchronise clock dividers after the divisors (SMx_CLKDIV) have been changed on-the-fly.
//
// SetClkdivrestart sets the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterCtrlType) SetClkdivrestart(bits uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf)|((uint32(bits)<<RegisterCtrlFieldClkdivrestartShift)&RegisterCtrlFieldClkdivrestartMask))
}

const (
	RegisterCtrlFieldPrevpiomaskShift = 16
	RegisterCtrlFieldPrevpiomaskMask  = 0xf0000
)

// GetPrevpiomask A mask of state machines in the neighbouring lower-numbered PIO block in the system (or the highest-numbered PIO block if this is PIO block 0) to which to apply the operations specified by OP_CLKDIV_RESTART, OP_ENABLE, OP_DISABLE in the same write. This allows state machines in a neighbouring PIO block to be started/stopped/clock-synced exactly simultaneously with a write to this PIO block's CTRL register. Neighbouring PIO blocks are disconnected (status signals tied to 0 and control signals ignored) if one block is accessible to NonSecure code, and one is not.
func (r *RegisterCtrlType) GetPrevpiomask() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldPrevpiomaskMask) >> RegisterCtrlFieldPrevpiomaskShift)
}

// SetPrevpiomask A mask of state machines in the neighbouring lower-numbered PIO block in the system (or the highest-numbered PIO block if this is PIO block 0) to which to apply the operations specified by OP_CLKDIV_RESTART, OP_ENABLE, OP_DISABLE in the same write. This allows state machines in a neighbouring PIO block to be started/stopped/clock-synced exactly simultaneously with a write to this PIO block's CTRL register. Neighbouring PIO blocks are disconnected (status signals tied to 0 and control signals ignored) if one block is accessible to NonSecure code, and one is not.
//
// SetPrevpiomask sets the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterCtrlType) SetPrevpiomask(bits uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf)|((uint32(bits)<<RegisterCtrlFieldPrevpiomaskShift)&RegisterCtrlFieldPrevpiomaskMask))
}

const (
	RegisterCtrlFieldNextpiomaskShift = 20
	RegisterCtrlFieldNextpiomaskMask  = 0xf00000
)

// GetNextpiomask A mask of state machines in the neighbouring higher-numbered PIO block in the system (or PIO block 0 if this is the highest-numbered PIO block) to which to apply the operations specified by NEXTPREV_CLKDIV_RESTART, NEXTPREV_SM_ENABLE, and NEXTPREV_SM_DISABLE in the same write. This allows state machines in a neighbouring PIO block to be started/stopped/clock-synced exactly simultaneously with a write to this PIO block's CTRL register. Note that in a system with two PIOs, NEXT_PIO_MASK and PREV_PIO_MASK actually indicate the same PIO block. In this case the effects are applied cumulatively (as though the masks were OR'd together). Neighbouring PIO blocks are disconnected (status signals tied to 0 and control signals ignored) if one block is accessible to NonSecure code, and one is not.
func (r *RegisterCtrlType) GetNextpiomask() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldNextpiomaskMask) >> RegisterCtrlFieldNextpiomaskShift)
}

// SetNextpiomask A mask of state machines in the neighbouring higher-numbered PIO block in the system (or PIO block 0 if this is the highest-numbered PIO block) to which to apply the operations specified by NEXTPREV_CLKDIV_RESTART, NEXTPREV_SM_ENABLE, and NEXTPREV_SM_DISABLE in the same write. This allows state machines in a neighbouring PIO block to be started/stopped/clock-synced exactly simultaneously with a write to this PIO block's CTRL register. Note that in a system with two PIOs, NEXT_PIO_MASK and PREV_PIO_MASK actually indicate the same PIO block. In this case the effects are applied cumulatively (as though the masks were OR'd together). Neighbouring PIO blocks are disconnected (status signals tied to 0 and control signals ignored) if one block is accessible to NonSecure code, and one is not.
//
// SetNextpiomask sets the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterCtrlType) SetNextpiomask(bits uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf)|((uint32(bits)<<RegisterCtrlFieldNextpiomaskShift)&RegisterCtrlFieldNextpiomaskMask))
}

const (
	RegisterCtrlFieldNextprevsmenableShift = 24
	RegisterCtrlFieldNextprevsmenableMask  = 0x1000000
)

// GetNextprevsmenable Write 1 to enable state machines in neighbouring PIO blocks, as specified by NEXT_PIO_MASK and PREV_PIO_MASK in the same write. This is equivalent to setting the corresponding SM_ENABLE bits in those PIOs' CTRL registers. If both OTHERS_SM_ENABLE and OTHERS_SM_DISABLE are set, the disable takes precedence.
func (r *RegisterCtrlType) GetNextprevsmenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldNextprevsmenableMask) != 0
}

// SetNextprevsmenable Write 1 to enable state machines in neighbouring PIO blocks, as specified by NEXT_PIO_MASK and PREV_PIO_MASK in the same write. This is equivalent to setting the corresponding SM_ENABLE bits in those PIOs' CTRL registers. If both OTHERS_SM_ENABLE and OTHERS_SM_DISABLE are set, the disable takes precedence.
//
// SetNextprevsmenable sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlType) SetNextprevsmenable() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf)|RegisterCtrlFieldNextprevsmenableMask)
}

const (
	RegisterCtrlFieldNextprevsmdisableShift = 25
	RegisterCtrlFieldNextprevsmdisableMask  = 0x2000000
)

// GetNextprevsmdisable Write 1 to disable state machines in neighbouring PIO blocks, as specified by NEXT_PIO_MASK and PREV_PIO_MASK in the same write. This is equivalent to clearing the corresponding SM_ENABLE bits in those PIOs' CTRL registers.
func (r *RegisterCtrlType) GetNextprevsmdisable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldNextprevsmdisableMask) != 0
}

// SetNextprevsmdisable Write 1 to disable state machines in neighbouring PIO blocks, as specified by NEXT_PIO_MASK and PREV_PIO_MASK in the same write. This is equivalent to clearing the corresponding SM_ENABLE bits in those PIOs' CTRL registers.
//
// SetNextprevsmdisable sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlType) SetNextprevsmdisable() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf)|RegisterCtrlFieldNextprevsmdisableMask)
}

const (
	RegisterCtrlFieldNextprevclkdivrestartShift = 26
	RegisterCtrlFieldNextprevclkdivrestartMask  = 0x4000000
)

// GetNextprevclkdivrestart Write 1 to restart the clock dividers of state machines in neighbouring PIO blocks, as specified by NEXT_PIO_MASK and PREV_PIO_MASK in the same write. This is equivalent to writing 1 to the corresponding CLKDIV_RESTART bits in those PIOs' CTRL registers.
func (r *RegisterCtrlType) GetNextprevclkdivrestart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldNextprevclkdivrestartMask) != 0
}

// SetNextprevclkdivrestart Write 1 to restart the clock dividers of state machines in neighbouring PIO blocks, as specified by NEXT_PIO_MASK and PREV_PIO_MASK in the same write. This is equivalent to writing 1 to the corresponding CLKDIV_RESTART bits in those PIOs' CTRL registers.
//
// SetNextprevclkdivrestart sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlType) SetNextprevclkdivrestart() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf)|RegisterCtrlFieldNextprevclkdivrestartMask)
}

// RegisterFstatType FIFO status register
type RegisterFstatType uint32

func (r *RegisterFstatType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFstatType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFstatType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFstatType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFstatType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFstatFieldRxfullShift = 0
	RegisterFstatFieldRxfullMask  = 0xf
)

// GetRxfull State machine RX FIFO is full
func (r *RegisterFstatType) GetRxfull() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFstatFieldRxfullMask) >> RegisterFstatFieldRxfullShift)
}

const (
	RegisterFstatFieldRxemptyShift = 8
	RegisterFstatFieldRxemptyMask  = 0xf00
)

// GetRxempty State machine RX FIFO is empty
func (r *RegisterFstatType) GetRxempty() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFstatFieldRxemptyMask) >> RegisterFstatFieldRxemptyShift)
}

const (
	RegisterFstatFieldTxfullShift = 16
	RegisterFstatFieldTxfullMask  = 0xf0000
)

// GetTxfull State machine TX FIFO is full
func (r *RegisterFstatType) GetTxfull() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFstatFieldTxfullMask) >> RegisterFstatFieldTxfullShift)
}

const (
	RegisterFstatFieldTxemptyShift = 24
	RegisterFstatFieldTxemptyMask  = 0xf000000
)

// GetTxempty State machine TX FIFO is empty
func (r *RegisterFstatType) GetTxempty() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFstatFieldTxemptyMask) >> RegisterFstatFieldTxemptyShift)
}

// RegisterFdebugType FIFO debug register
type RegisterFdebugType uint32

func (r *RegisterFdebugType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFdebugType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterFdebugType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterFdebugType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterFdebugType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFdebugFieldRxstallShift = 0
	RegisterFdebugFieldRxstallMask  = 0xf
)

// GetRxstall State machine has stalled on full RX FIFO during a blocking PUSH, or an IN with autopush enabled. This flag is also set when a nonblocking PUSH to a full FIFO took place, in which case the state machine has dropped data. Write 1 to clear.
func (r *RegisterFdebugType) GetRxstall() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFdebugFieldRxstallMask) >> RegisterFdebugFieldRxstallShift)
}

// ClearRxstall State machine has stalled on full RX FIFO during a blocking PUSH, or an IN with autopush enabled. This flag is also set when a nonblocking PUSH to a full FIFO took place, in which case the state machine has dropped data. Write 1 to clear.
//
// ClearRxstall clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterFdebugType) ClearRxstall(bits uint8) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterFdebugFieldRxstallShift) & RegisterFdebugFieldRxstallMask))
}

const (
	RegisterFdebugFieldRxunderShift = 8
	RegisterFdebugFieldRxunderMask  = 0xf00
)

// GetRxunder RX FIFO underflow (i.e. read-on-empty by the system) has occurred. Write 1 to clear. Note that read-on-empty does not perturb the state of the FIFO in any way, but the data returned by reading from an empty FIFO is undefined, so this flag generally only becomes set due to some kind of software error.
func (r *RegisterFdebugType) GetRxunder() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFdebugFieldRxunderMask) >> RegisterFdebugFieldRxunderShift)
}

// ClearRxunder RX FIFO underflow (i.e. read-on-empty by the system) has occurred. Write 1 to clear. Note that read-on-empty does not perturb the state of the FIFO in any way, but the data returned by reading from an empty FIFO is undefined, so this flag generally only becomes set due to some kind of software error.
//
// ClearRxunder clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterFdebugType) ClearRxunder(bits uint8) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterFdebugFieldRxunderShift) & RegisterFdebugFieldRxunderMask))
}

const (
	RegisterFdebugFieldTxoverShift = 16
	RegisterFdebugFieldTxoverMask  = 0xf0000
)

// GetTxover TX FIFO overflow (i.e. write-on-full by the system) has occurred. Write 1 to clear. Note that write-on-full does not alter the state or contents of the FIFO in any way, but the data that the system attempted to write is dropped, so if this flag is set, your software has quite likely dropped some data on the floor.
func (r *RegisterFdebugType) GetTxover() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFdebugFieldTxoverMask) >> RegisterFdebugFieldTxoverShift)
}

// ClearTxover TX FIFO overflow (i.e. write-on-full by the system) has occurred. Write 1 to clear. Note that write-on-full does not alter the state or contents of the FIFO in any way, but the data that the system attempted to write is dropped, so if this flag is set, your software has quite likely dropped some data on the floor.
//
// ClearTxover clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterFdebugType) ClearTxover(bits uint8) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterFdebugFieldTxoverShift) & RegisterFdebugFieldTxoverMask))
}

const (
	RegisterFdebugFieldTxstallShift = 24
	RegisterFdebugFieldTxstallMask  = 0xf000000
)

// GetTxstall State machine has stalled on empty TX FIFO during a blocking PULL, or an OUT with autopull enabled. Write 1 to clear.
func (r *RegisterFdebugType) GetTxstall() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFdebugFieldTxstallMask) >> RegisterFdebugFieldTxstallShift)
}

// ClearTxstall State machine has stalled on empty TX FIFO during a blocking PULL, or an OUT with autopull enabled. Write 1 to clear.
//
// ClearTxstall clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterFdebugType) ClearTxstall(bits uint8) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterFdebugFieldTxstallShift) & RegisterFdebugFieldTxstallMask))
}

// RegisterFlevelType FIFO levels
type RegisterFlevelType uint32

func (r *RegisterFlevelType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFlevelType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFlevelType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFlevelType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFlevelType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFlevelFieldTx0Shift = 0
	RegisterFlevelFieldTx0Mask  = 0xf
)

func (r *RegisterFlevelType) GetTx0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFlevelFieldTx0Mask) >> RegisterFlevelFieldTx0Shift)
}

const (
	RegisterFlevelFieldRx0Shift = 4
	RegisterFlevelFieldRx0Mask  = 0xf0
)

func (r *RegisterFlevelType) GetRx0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFlevelFieldRx0Mask) >> RegisterFlevelFieldRx0Shift)
}

const (
	RegisterFlevelFieldTx1Shift = 8
	RegisterFlevelFieldTx1Mask  = 0xf00
)

func (r *RegisterFlevelType) GetTx1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFlevelFieldTx1Mask) >> RegisterFlevelFieldTx1Shift)
}

const (
	RegisterFlevelFieldRx1Shift = 12
	RegisterFlevelFieldRx1Mask  = 0xf000
)

func (r *RegisterFlevelType) GetRx1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFlevelFieldRx1Mask) >> RegisterFlevelFieldRx1Shift)
}

const (
	RegisterFlevelFieldTx2Shift = 16
	RegisterFlevelFieldTx2Mask  = 0xf0000
)

func (r *RegisterFlevelType) GetTx2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFlevelFieldTx2Mask) >> RegisterFlevelFieldTx2Shift)
}

const (
	RegisterFlevelFieldRx2Shift = 20
	RegisterFlevelFieldRx2Mask  = 0xf00000
)

func (r *RegisterFlevelType) GetRx2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFlevelFieldRx2Mask) >> RegisterFlevelFieldRx2Shift)
}

const (
	RegisterFlevelFieldTx3Shift = 24
	RegisterFlevelFieldTx3Mask  = 0xf000000
)

func (r *RegisterFlevelType) GetTx3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFlevelFieldTx3Mask) >> RegisterFlevelFieldTx3Shift)
}

const (
	RegisterFlevelFieldRx3Shift = 28
	RegisterFlevelFieldRx3Mask  = 0xf0000000
)

func (r *RegisterFlevelType) GetRx3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFlevelFieldRx3Mask) >> RegisterFlevelFieldRx3Shift)
}

// RegisterTxf0Type Direct write access to the TX FIFO for this state machine. Each write pushes one word to the FIFO. Attempting to write to a full FIFO has no effect on the FIFO state or contents, and sets the sticky FDEBUG_TXOVER error flag for this FIFO.
type RegisterTxf0Type uint32

func (r *RegisterTxf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxf0FieldTxf0Shift = 0
	RegisterTxf0FieldTxf0Mask  = 0xffffffff
)

func (r *RegisterTxf0Type) SetTxf0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxf0FieldTxf0Mask)|(uint32(value)<<RegisterTxf0FieldTxf0Shift))
}

// RegisterTxf1Type Direct write access to the TX FIFO for this state machine. Each write pushes one word to the FIFO. Attempting to write to a full FIFO has no effect on the FIFO state or contents, and sets the sticky FDEBUG_TXOVER error flag for this FIFO.
type RegisterTxf1Type uint32

func (r *RegisterTxf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxf1FieldTxf1Shift = 0
	RegisterTxf1FieldTxf1Mask  = 0xffffffff
)

func (r *RegisterTxf1Type) SetTxf1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxf1FieldTxf1Mask)|(uint32(value)<<RegisterTxf1FieldTxf1Shift))
}

// RegisterTxf2Type Direct write access to the TX FIFO for this state machine. Each write pushes one word to the FIFO. Attempting to write to a full FIFO has no effect on the FIFO state or contents, and sets the sticky FDEBUG_TXOVER error flag for this FIFO.
type RegisterTxf2Type uint32

func (r *RegisterTxf2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxf2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxf2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxf2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxf2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxf2FieldTxf2Shift = 0
	RegisterTxf2FieldTxf2Mask  = 0xffffffff
)

func (r *RegisterTxf2Type) SetTxf2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxf2FieldTxf2Mask)|(uint32(value)<<RegisterTxf2FieldTxf2Shift))
}

// RegisterTxf3Type Direct write access to the TX FIFO for this state machine. Each write pushes one word to the FIFO. Attempting to write to a full FIFO has no effect on the FIFO state or contents, and sets the sticky FDEBUG_TXOVER error flag for this FIFO.
type RegisterTxf3Type uint32

func (r *RegisterTxf3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxf3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxf3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxf3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxf3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxf3FieldTxf3Shift = 0
	RegisterTxf3FieldTxf3Mask  = 0xffffffff
)

func (r *RegisterTxf3Type) SetTxf3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxf3FieldTxf3Mask)|(uint32(value)<<RegisterTxf3FieldTxf3Shift))
}

// RegisterRxf0Type Direct read access to the RX FIFO for this state machine. Each read pops one word from the FIFO. Attempting to read from an empty FIFO has no effect on the FIFO state, and sets the sticky FDEBUG_RXUNDER error flag for this FIFO. The data returned to the system on a read from an empty FIFO is undefined.
type RegisterRxf0Type uint32

func (r *RegisterRxf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxf0FieldRxf0Shift = 0
	RegisterRxf0FieldRxf0Mask  = 0xffffffff
)

func (r *RegisterRxf0Type) GetRxf0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRxf0FieldRxf0Mask) >> RegisterRxf0FieldRxf0Shift)
}

// RegisterRxf1Type Direct read access to the RX FIFO for this state machine. Each read pops one word from the FIFO. Attempting to read from an empty FIFO has no effect on the FIFO state, and sets the sticky FDEBUG_RXUNDER error flag for this FIFO. The data returned to the system on a read from an empty FIFO is undefined.
type RegisterRxf1Type uint32

func (r *RegisterRxf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxf1FieldRxf1Shift = 0
	RegisterRxf1FieldRxf1Mask  = 0xffffffff
)

func (r *RegisterRxf1Type) GetRxf1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRxf1FieldRxf1Mask) >> RegisterRxf1FieldRxf1Shift)
}

// RegisterRxf2Type Direct read access to the RX FIFO for this state machine. Each read pops one word from the FIFO. Attempting to read from an empty FIFO has no effect on the FIFO state, and sets the sticky FDEBUG_RXUNDER error flag for this FIFO. The data returned to the system on a read from an empty FIFO is undefined.
type RegisterRxf2Type uint32

func (r *RegisterRxf2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxf2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxf2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxf2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxf2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxf2FieldRxf2Shift = 0
	RegisterRxf2FieldRxf2Mask  = 0xffffffff
)

func (r *RegisterRxf2Type) GetRxf2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRxf2FieldRxf2Mask) >> RegisterRxf2FieldRxf2Shift)
}

// RegisterRxf3Type Direct read access to the RX FIFO for this state machine. Each read pops one word from the FIFO. Attempting to read from an empty FIFO has no effect on the FIFO state, and sets the sticky FDEBUG_RXUNDER error flag for this FIFO. The data returned to the system on a read from an empty FIFO is undefined.
type RegisterRxf3Type uint32

func (r *RegisterRxf3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxf3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxf3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxf3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxf3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxf3FieldRxf3Shift = 0
	RegisterRxf3FieldRxf3Mask  = 0xffffffff
)

func (r *RegisterRxf3Type) GetRxf3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRxf3FieldRxf3Mask) >> RegisterRxf3FieldRxf3Shift)
}

// RegisterIrqType State machine IRQ flags register. Write 1 to clear. There are eight state machine IRQ flags, which can be set, cleared, and waited on by the state machines. There's no fixed association between flags and state machines -- any state machine can use any flag. Any of the eight flags can be used for timing synchronisation between state machines, using IRQ and WAIT instructions. Any combination of the eight flags can also routed out to either of the two system-level interrupt requests, alongside FIFO status interrupts -- see e.g. IRQ0_INTE.
type RegisterIrqType uint32

func (r *RegisterIrqType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIrqType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIrqType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIrqType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIrqType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIrqFieldIrqShift = 0
	RegisterIrqFieldIrqMask  = 0xff
)

func (r *RegisterIrqType) GetIrq() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIrqFieldIrqMask) >> RegisterIrqFieldIrqShift)
}

// ClearIrq clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterIrqType) ClearIrq(bits uint8) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterIrqFieldIrqShift) & RegisterIrqFieldIrqMask))
}

// RegisterIrqforceType Writing a 1 to each of these bits will forcibly assert the corresponding IRQ. Note this is different to the INTF register: writing here affects PIO internal state. INTF just asserts the processor-facing IRQ signal for testing ISRs, and is not visible to the state machines.
type RegisterIrqforceType uint32

func (r *RegisterIrqforceType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIrqforceType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIrqforceType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIrqforceType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIrqforceType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIrqforceFieldIrqforceShift = 0
	RegisterIrqforceFieldIrqforceMask  = 0xff
)

func (r *RegisterIrqforceType) SetIrqforce(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIrqforceFieldIrqforceMask)|(uint32(value)<<RegisterIrqforceFieldIrqforceShift))
}

// RegisterInputsyncbypassType There is a 2-flipflop synchronizer on each GPIO input, which protects PIO logic from metastabilities. This increases input delay, and for fast synchronous IO (e.g. SPI) these synchronizers may need to be bypassed. Each bit in this register corresponds to one GPIO. 0 -> input is synchronized (default) 1 -> synchronizer is bypassed If in doubt, leave this register as all zeroes.
type RegisterInputsyncbypassType uint32

func (r *RegisterInputsyncbypassType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInputsyncbypassType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInputsyncbypassType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInputsyncbypassType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInputsyncbypassType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInputsyncbypassFieldInputsyncbypassShift = 0
	RegisterInputsyncbypassFieldInputsyncbypassMask  = 0xffffffff
)

func (r *RegisterInputsyncbypassType) GetInputsyncbypass() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInputsyncbypassFieldInputsyncbypassMask) >> RegisterInputsyncbypassFieldInputsyncbypassShift)
}

func (r *RegisterInputsyncbypassType) SetInputsyncbypass(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInputsyncbypassFieldInputsyncbypassMask)|(uint32(value)<<RegisterInputsyncbypassFieldInputsyncbypassShift))
}

// RegisterDbgpadoutType Read to sample the pad output values PIO is currently driving to the GPIOs. On RP2040 there are 30 GPIOs, so the two most significant bits are hardwired to 0.
type RegisterDbgpadoutType uint32

func (r *RegisterDbgpadoutType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDbgpadoutType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDbgpadoutType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDbgpadoutType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDbgpadoutType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDbgpadoutFieldDbgpadoutShift = 0
	RegisterDbgpadoutFieldDbgpadoutMask  = 0xffffffff
)

func (r *RegisterDbgpadoutType) GetDbgpadout() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDbgpadoutFieldDbgpadoutMask) >> RegisterDbgpadoutFieldDbgpadoutShift)
}

// RegisterDbgpadoeType Read to sample the pad output enables (direction) PIO is currently driving to the GPIOs. On RP2040 there are 30 GPIOs, so the two most significant bits are hardwired to 0.
type RegisterDbgpadoeType uint32

func (r *RegisterDbgpadoeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDbgpadoeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDbgpadoeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDbgpadoeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDbgpadoeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDbgpadoeFieldDbgpadoeShift = 0
	RegisterDbgpadoeFieldDbgpadoeMask  = 0xffffffff
)

func (r *RegisterDbgpadoeType) GetDbgpadoe() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDbgpadoeFieldDbgpadoeMask) >> RegisterDbgpadoeFieldDbgpadoeShift)
}

// RegisterDbgcfginfoType The PIO hardware has some free parameters that may vary between chip products. These should be provided in the chip datasheet, but are also exposed here.
type RegisterDbgcfginfoType uint32

func (r *RegisterDbgcfginfoType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDbgcfginfoType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDbgcfginfoType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDbgcfginfoType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDbgcfginfoType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDbgcfginfoFieldFifodepthShift = 0
	RegisterDbgcfginfoFieldFifodepthMask  = 0x3f
)

// GetFifodepth The depth of the state machine TX/RX FIFOs, measured in words. Joining fifos via SHIFTCTRL_FJOIN gives one FIFO with double this depth.
func (r *RegisterDbgcfginfoType) GetFifodepth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDbgcfginfoFieldFifodepthMask) >> RegisterDbgcfginfoFieldFifodepthShift)
}

const (
	RegisterDbgcfginfoFieldSmcountShift = 8
	RegisterDbgcfginfoFieldSmcountMask  = 0xf00
)

// GetSmcount The number of state machines this PIO instance is equipped with.
func (r *RegisterDbgcfginfoType) GetSmcount() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDbgcfginfoFieldSmcountMask) >> RegisterDbgcfginfoFieldSmcountShift)
}

const (
	RegisterDbgcfginfoFieldImemsizeShift = 16
	RegisterDbgcfginfoFieldImemsizeMask  = 0x3f0000
)

// GetImemsize The size of the instruction memory, measured in units of one instruction
func (r *RegisterDbgcfginfoType) GetImemsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDbgcfginfoFieldImemsizeMask) >> RegisterDbgcfginfoFieldImemsizeShift)
}

type RegisterDbgcfginfoFieldVersionEnumType uint8

const (
	// RegisterDbgcfginfoFieldVersionEnumV0 Version 0 (RP2040)
	RegisterDbgcfginfoFieldVersionEnumV0 RegisterDbgcfginfoFieldVersionEnumType = 0x0

	// RegisterDbgcfginfoFieldVersionEnumV1 Version 1 (RP2350)
	RegisterDbgcfginfoFieldVersionEnumV1 RegisterDbgcfginfoFieldVersionEnumType = 0x1

	RegisterDbgcfginfoFieldVersionShift = 28
	RegisterDbgcfginfoFieldVersionMask  = 0xf0000000
)

// GetVersion Version of the core PIO hardware.
func (r *RegisterDbgcfginfoType) GetVersion() RegisterDbgcfginfoFieldVersionEnumType {
	return RegisterDbgcfginfoFieldVersionEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterDbgcfginfoFieldVersionMask) >> RegisterDbgcfginfoFieldVersionShift)
}

// RegisterInstrmem0Type Write-only access to instruction memory location 0
type RegisterInstrmem0Type uint32

func (r *RegisterInstrmem0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInstrmem0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInstrmem0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInstrmem0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInstrmem0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInstrmem0FieldInstrmem0Shift = 0
	RegisterInstrmem0FieldInstrmem0Mask  = 0xffff
)

func (r *RegisterInstrmem0Type) SetInstrmem0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInstrmem0FieldInstrmem0Mask)|(uint32(value)<<RegisterInstrmem0FieldInstrmem0Shift))
}

// RegisterInstrmem1Type Write-only access to instruction memory location 1
type RegisterInstrmem1Type uint32

func (r *RegisterInstrmem1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInstrmem1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInstrmem1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInstrmem1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInstrmem1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInstrmem1FieldInstrmem1Shift = 0
	RegisterInstrmem1FieldInstrmem1Mask  = 0xffff
)

func (r *RegisterInstrmem1Type) SetInstrmem1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInstrmem1FieldInstrmem1Mask)|(uint32(value)<<RegisterInstrmem1FieldInstrmem1Shift))
}

// RegisterInstrmem2Type Write-only access to instruction memory location 2
type RegisterInstrmem2Type uint32

func (r *RegisterInstrmem2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInstrmem2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInstrmem2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInstrmem2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInstrmem2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInstrmem2FieldInstrmem2Shift = 0
	RegisterInstrmem2FieldInstrmem2Mask  = 0xffff
)

func (r *RegisterInstrmem2Type) SetInstrmem2(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInstrmem2FieldInstrmem2Mask)|(uint32(value)<<RegisterInstrmem2FieldInstrmem2Shift))
}

// RegisterInstrmem3Type Write-only access to instruction memory location 3
type RegisterInstrmem3Type uint32

func (r *RegisterInstrmem3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInstrmem3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInstrmem3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInstrmem3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInstrmem3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInstrmem3FieldInstrmem3Shift = 0
	RegisterInstrmem3FieldInstrmem3Mask  = 0xffff
)

func (r *RegisterInstrmem3Type) SetInstrmem3(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInstrmem3FieldInstrmem3Mask)|(uint32(value)<<RegisterInstrmem3FieldInstrmem3Shift))
}

// RegisterInstrmem4Type Write-only access to instruction memory location 4
type RegisterInstrmem4Type uint32

func (r *RegisterInstrmem4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInstrmem4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInstrmem4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInstrmem4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInstrmem4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInstrmem4FieldInstrmem4Shift = 0
	RegisterInstrmem4FieldInstrmem4Mask  = 0xffff
)

func (r *RegisterInstrmem4Type) SetInstrmem4(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInstrmem4FieldInstrmem4Mask)|(uint32(value)<<RegisterInstrmem4FieldInstrmem4Shift))
}

// RegisterInstrmem5Type Write-only access to instruction memory location 5
type RegisterInstrmem5Type uint32

func (r *RegisterInstrmem5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInstrmem5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInstrmem5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInstrmem5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInstrmem5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInstrmem5FieldInstrmem5Shift = 0
	RegisterInstrmem5FieldInstrmem5Mask  = 0xffff
)

func (r *RegisterInstrmem5Type) SetInstrmem5(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInstrmem5FieldInstrmem5Mask)|(uint32(value)<<RegisterInstrmem5FieldInstrmem5Shift))
}

// RegisterInstrmem6Type Write-only access to instruction memory location 6
type RegisterInstrmem6Type uint32

func (r *RegisterInstrmem6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInstrmem6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInstrmem6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInstrmem6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInstrmem6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInstrmem6FieldInstrmem6Shift = 0
	RegisterInstrmem6FieldInstrmem6Mask  = 0xffff
)

func (r *RegisterInstrmem6Type) SetInstrmem6(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInstrmem6FieldInstrmem6Mask)|(uint32(value)<<RegisterInstrmem6FieldInstrmem6Shift))
}

// RegisterInstrmem7Type Write-only access to instruction memory location 7
type RegisterInstrmem7Type uint32

func (r *RegisterInstrmem7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInstrmem7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInstrmem7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInstrmem7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInstrmem7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInstrmem7FieldInstrmem7Shift = 0
	RegisterInstrmem7FieldInstrmem7Mask  = 0xffff
)

func (r *RegisterInstrmem7Type) SetInstrmem7(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInstrmem7FieldInstrmem7Mask)|(uint32(value)<<RegisterInstrmem7FieldInstrmem7Shift))
}

// RegisterInstrmem8Type Write-only access to instruction memory location 8
type RegisterInstrmem8Type uint32

func (r *RegisterInstrmem8Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInstrmem8Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInstrmem8Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInstrmem8Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInstrmem8Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInstrmem8FieldInstrmem8Shift = 0
	RegisterInstrmem8FieldInstrmem8Mask  = 0xffff
)

func (r *RegisterInstrmem8Type) SetInstrmem8(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInstrmem8FieldInstrmem8Mask)|(uint32(value)<<RegisterInstrmem8FieldInstrmem8Shift))
}

// RegisterInstrmem9Type Write-only access to instruction memory location 9
type RegisterInstrmem9Type uint32

func (r *RegisterInstrmem9Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInstrmem9Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInstrmem9Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInstrmem9Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInstrmem9Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInstrmem9FieldInstrmem9Shift = 0
	RegisterInstrmem9FieldInstrmem9Mask  = 0xffff
)

func (r *RegisterInstrmem9Type) SetInstrmem9(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInstrmem9FieldInstrmem9Mask)|(uint32(value)<<RegisterInstrmem9FieldInstrmem9Shift))
}

// RegisterInstrmem10Type Write-only access to instruction memory location 10
type RegisterInstrmem10Type uint32

func (r *RegisterInstrmem10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInstrmem10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInstrmem10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInstrmem10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInstrmem10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInstrmem10FieldInstrmem10Shift = 0
	RegisterInstrmem10FieldInstrmem10Mask  = 0xffff
)

func (r *RegisterInstrmem10Type) SetInstrmem10(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInstrmem10FieldInstrmem10Mask)|(uint32(value)<<RegisterInstrmem10FieldInstrmem10Shift))
}

// RegisterInstrmem11Type Write-only access to instruction memory location 11
type RegisterInstrmem11Type uint32

func (r *RegisterInstrmem11Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInstrmem11Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInstrmem11Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInstrmem11Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInstrmem11Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInstrmem11FieldInstrmem11Shift = 0
	RegisterInstrmem11FieldInstrmem11Mask  = 0xffff
)

func (r *RegisterInstrmem11Type) SetInstrmem11(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInstrmem11FieldInstrmem11Mask)|(uint32(value)<<RegisterInstrmem11FieldInstrmem11Shift))
}

// RegisterInstrmem12Type Write-only access to instruction memory location 12
type RegisterInstrmem12Type uint32

func (r *RegisterInstrmem12Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInstrmem12Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInstrmem12Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInstrmem12Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInstrmem12Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInstrmem12FieldInstrmem12Shift = 0
	RegisterInstrmem12FieldInstrmem12Mask  = 0xffff
)

func (r *RegisterInstrmem12Type) SetInstrmem12(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInstrmem12FieldInstrmem12Mask)|(uint32(value)<<RegisterInstrmem12FieldInstrmem12Shift))
}

// RegisterInstrmem13Type Write-only access to instruction memory location 13
type RegisterInstrmem13Type uint32

func (r *RegisterInstrmem13Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInstrmem13Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInstrmem13Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInstrmem13Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInstrmem13Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInstrmem13FieldInstrmem13Shift = 0
	RegisterInstrmem13FieldInstrmem13Mask  = 0xffff
)

func (r *RegisterInstrmem13Type) SetInstrmem13(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInstrmem13FieldInstrmem13Mask)|(uint32(value)<<RegisterInstrmem13FieldInstrmem13Shift))
}

// RegisterInstrmem14Type Write-only access to instruction memory location 14
type RegisterInstrmem14Type uint32

func (r *RegisterInstrmem14Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInstrmem14Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInstrmem14Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInstrmem14Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInstrmem14Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInstrmem14FieldInstrmem14Shift = 0
	RegisterInstrmem14FieldInstrmem14Mask  = 0xffff
)

func (r *RegisterInstrmem14Type) SetInstrmem14(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInstrmem14FieldInstrmem14Mask)|(uint32(value)<<RegisterInstrmem14FieldInstrmem14Shift))
}

// RegisterInstrmem15Type Write-only access to instruction memory location 15
type RegisterInstrmem15Type uint32

func (r *RegisterInstrmem15Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInstrmem15Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInstrmem15Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInstrmem15Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInstrmem15Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInstrmem15FieldInstrmem15Shift = 0
	RegisterInstrmem15FieldInstrmem15Mask  = 0xffff
)

func (r *RegisterInstrmem15Type) SetInstrmem15(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInstrmem15FieldInstrmem15Mask)|(uint32(value)<<RegisterInstrmem15FieldInstrmem15Shift))
}

// RegisterInstrmem16Type Write-only access to instruction memory location 16
type RegisterInstrmem16Type uint32

func (r *RegisterInstrmem16Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInstrmem16Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInstrmem16Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInstrmem16Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInstrmem16Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInstrmem16FieldInstrmem16Shift = 0
	RegisterInstrmem16FieldInstrmem16Mask  = 0xffff
)

func (r *RegisterInstrmem16Type) SetInstrmem16(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInstrmem16FieldInstrmem16Mask)|(uint32(value)<<RegisterInstrmem16FieldInstrmem16Shift))
}

// RegisterInstrmem17Type Write-only access to instruction memory location 17
type RegisterInstrmem17Type uint32

func (r *RegisterInstrmem17Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInstrmem17Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInstrmem17Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInstrmem17Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInstrmem17Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInstrmem17FieldInstrmem17Shift = 0
	RegisterInstrmem17FieldInstrmem17Mask  = 0xffff
)

func (r *RegisterInstrmem17Type) SetInstrmem17(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInstrmem17FieldInstrmem17Mask)|(uint32(value)<<RegisterInstrmem17FieldInstrmem17Shift))
}

// RegisterInstrmem18Type Write-only access to instruction memory location 18
type RegisterInstrmem18Type uint32

func (r *RegisterInstrmem18Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInstrmem18Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInstrmem18Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInstrmem18Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInstrmem18Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInstrmem18FieldInstrmem18Shift = 0
	RegisterInstrmem18FieldInstrmem18Mask  = 0xffff
)

func (r *RegisterInstrmem18Type) SetInstrmem18(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInstrmem18FieldInstrmem18Mask)|(uint32(value)<<RegisterInstrmem18FieldInstrmem18Shift))
}

// RegisterInstrmem19Type Write-only access to instruction memory location 19
type RegisterInstrmem19Type uint32

func (r *RegisterInstrmem19Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInstrmem19Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInstrmem19Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInstrmem19Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInstrmem19Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInstrmem19FieldInstrmem19Shift = 0
	RegisterInstrmem19FieldInstrmem19Mask  = 0xffff
)

func (r *RegisterInstrmem19Type) SetInstrmem19(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInstrmem19FieldInstrmem19Mask)|(uint32(value)<<RegisterInstrmem19FieldInstrmem19Shift))
}

// RegisterInstrmem20Type Write-only access to instruction memory location 20
type RegisterInstrmem20Type uint32

func (r *RegisterInstrmem20Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInstrmem20Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInstrmem20Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInstrmem20Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInstrmem20Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInstrmem20FieldInstrmem20Shift = 0
	RegisterInstrmem20FieldInstrmem20Mask  = 0xffff
)

func (r *RegisterInstrmem20Type) SetInstrmem20(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInstrmem20FieldInstrmem20Mask)|(uint32(value)<<RegisterInstrmem20FieldInstrmem20Shift))
}

// RegisterInstrmem21Type Write-only access to instruction memory location 21
type RegisterInstrmem21Type uint32

func (r *RegisterInstrmem21Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInstrmem21Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInstrmem21Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInstrmem21Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInstrmem21Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInstrmem21FieldInstrmem21Shift = 0
	RegisterInstrmem21FieldInstrmem21Mask  = 0xffff
)

func (r *RegisterInstrmem21Type) SetInstrmem21(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInstrmem21FieldInstrmem21Mask)|(uint32(value)<<RegisterInstrmem21FieldInstrmem21Shift))
}

// RegisterInstrmem22Type Write-only access to instruction memory location 22
type RegisterInstrmem22Type uint32

func (r *RegisterInstrmem22Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInstrmem22Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInstrmem22Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInstrmem22Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInstrmem22Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInstrmem22FieldInstrmem22Shift = 0
	RegisterInstrmem22FieldInstrmem22Mask  = 0xffff
)

func (r *RegisterInstrmem22Type) SetInstrmem22(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInstrmem22FieldInstrmem22Mask)|(uint32(value)<<RegisterInstrmem22FieldInstrmem22Shift))
}

// RegisterInstrmem23Type Write-only access to instruction memory location 23
type RegisterInstrmem23Type uint32

func (r *RegisterInstrmem23Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInstrmem23Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInstrmem23Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInstrmem23Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInstrmem23Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInstrmem23FieldInstrmem23Shift = 0
	RegisterInstrmem23FieldInstrmem23Mask  = 0xffff
)

func (r *RegisterInstrmem23Type) SetInstrmem23(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInstrmem23FieldInstrmem23Mask)|(uint32(value)<<RegisterInstrmem23FieldInstrmem23Shift))
}

// RegisterInstrmem24Type Write-only access to instruction memory location 24
type RegisterInstrmem24Type uint32

func (r *RegisterInstrmem24Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInstrmem24Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInstrmem24Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInstrmem24Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInstrmem24Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInstrmem24FieldInstrmem24Shift = 0
	RegisterInstrmem24FieldInstrmem24Mask  = 0xffff
)

func (r *RegisterInstrmem24Type) SetInstrmem24(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInstrmem24FieldInstrmem24Mask)|(uint32(value)<<RegisterInstrmem24FieldInstrmem24Shift))
}

// RegisterInstrmem25Type Write-only access to instruction memory location 25
type RegisterInstrmem25Type uint32

func (r *RegisterInstrmem25Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInstrmem25Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInstrmem25Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInstrmem25Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInstrmem25Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInstrmem25FieldInstrmem25Shift = 0
	RegisterInstrmem25FieldInstrmem25Mask  = 0xffff
)

func (r *RegisterInstrmem25Type) SetInstrmem25(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInstrmem25FieldInstrmem25Mask)|(uint32(value)<<RegisterInstrmem25FieldInstrmem25Shift))
}

// RegisterInstrmem26Type Write-only access to instruction memory location 26
type RegisterInstrmem26Type uint32

func (r *RegisterInstrmem26Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInstrmem26Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInstrmem26Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInstrmem26Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInstrmem26Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInstrmem26FieldInstrmem26Shift = 0
	RegisterInstrmem26FieldInstrmem26Mask  = 0xffff
)

func (r *RegisterInstrmem26Type) SetInstrmem26(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInstrmem26FieldInstrmem26Mask)|(uint32(value)<<RegisterInstrmem26FieldInstrmem26Shift))
}

// RegisterInstrmem27Type Write-only access to instruction memory location 27
type RegisterInstrmem27Type uint32

func (r *RegisterInstrmem27Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInstrmem27Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInstrmem27Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInstrmem27Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInstrmem27Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInstrmem27FieldInstrmem27Shift = 0
	RegisterInstrmem27FieldInstrmem27Mask  = 0xffff
)

func (r *RegisterInstrmem27Type) SetInstrmem27(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInstrmem27FieldInstrmem27Mask)|(uint32(value)<<RegisterInstrmem27FieldInstrmem27Shift))
}

// RegisterInstrmem28Type Write-only access to instruction memory location 28
type RegisterInstrmem28Type uint32

func (r *RegisterInstrmem28Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInstrmem28Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInstrmem28Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInstrmem28Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInstrmem28Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInstrmem28FieldInstrmem28Shift = 0
	RegisterInstrmem28FieldInstrmem28Mask  = 0xffff
)

func (r *RegisterInstrmem28Type) SetInstrmem28(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInstrmem28FieldInstrmem28Mask)|(uint32(value)<<RegisterInstrmem28FieldInstrmem28Shift))
}

// RegisterInstrmem29Type Write-only access to instruction memory location 29
type RegisterInstrmem29Type uint32

func (r *RegisterInstrmem29Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInstrmem29Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInstrmem29Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInstrmem29Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInstrmem29Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInstrmem29FieldInstrmem29Shift = 0
	RegisterInstrmem29FieldInstrmem29Mask  = 0xffff
)

func (r *RegisterInstrmem29Type) SetInstrmem29(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInstrmem29FieldInstrmem29Mask)|(uint32(value)<<RegisterInstrmem29FieldInstrmem29Shift))
}

// RegisterInstrmem30Type Write-only access to instruction memory location 30
type RegisterInstrmem30Type uint32

func (r *RegisterInstrmem30Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInstrmem30Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInstrmem30Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInstrmem30Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInstrmem30Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInstrmem30FieldInstrmem30Shift = 0
	RegisterInstrmem30FieldInstrmem30Mask  = 0xffff
)

func (r *RegisterInstrmem30Type) SetInstrmem30(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInstrmem30FieldInstrmem30Mask)|(uint32(value)<<RegisterInstrmem30FieldInstrmem30Shift))
}

// RegisterInstrmem31Type Write-only access to instruction memory location 31
type RegisterInstrmem31Type uint32

func (r *RegisterInstrmem31Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInstrmem31Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInstrmem31Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInstrmem31Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInstrmem31Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInstrmem31FieldInstrmem31Shift = 0
	RegisterInstrmem31FieldInstrmem31Mask  = 0xffff
)

func (r *RegisterInstrmem31Type) SetInstrmem31(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInstrmem31FieldInstrmem31Mask)|(uint32(value)<<RegisterInstrmem31FieldInstrmem31Shift))
}

// RegisterSm0clkdivType Clock divisor register for state machine 0 Frequency = clock freq / (CLKDIV_INT + CLKDIV_FRAC / 256)
type RegisterSm0clkdivType uint32

func (r *RegisterSm0clkdivType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSm0clkdivType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSm0clkdivType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSm0clkdivType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSm0clkdivType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSm0clkdivFieldFracShift = 8
	RegisterSm0clkdivFieldFracMask  = 0xff00
)

// GetFrac Fractional part of clock divisor
func (r *RegisterSm0clkdivType) GetFrac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm0clkdivFieldFracMask) >> RegisterSm0clkdivFieldFracShift)
}

// SetFrac Fractional part of clock divisor
func (r *RegisterSm0clkdivType) SetFrac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm0clkdivFieldFracMask)|(uint32(value)<<RegisterSm0clkdivFieldFracShift))
}

const (
	RegisterSm0clkdivFieldIntShift = 16
	RegisterSm0clkdivFieldIntMask  = 0xffff0000
)

// GetInt Effective frequency is sysclk/(int + frac/256). Value of 0 is interpreted as 65536. If INT is 0, FRAC must also be 0.
func (r *RegisterSm0clkdivType) GetInt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSm0clkdivFieldIntMask) >> RegisterSm0clkdivFieldIntShift)
}

// SetInt Effective frequency is sysclk/(int + frac/256). Value of 0 is interpreted as 65536. If INT is 0, FRAC must also be 0.
func (r *RegisterSm0clkdivType) SetInt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm0clkdivFieldIntMask)|(uint32(value)<<RegisterSm0clkdivFieldIntShift))
}

// RegisterSm0execctrlType Execution/behavioural settings for state machine 0
type RegisterSm0execctrlType uint32

func (r *RegisterSm0execctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSm0execctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSm0execctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSm0execctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSm0execctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSm0execctrlFieldStatus_nEnumType uint8

const (
	// RegisterSm0execctrlFieldStatusnEnumIrq Index 0-7 of an IRQ flag in this PIO block
	RegisterSm0execctrlFieldStatusnEnumIrq RegisterSm0execctrlFieldStatus_nEnumType = 0x0

	// RegisterSm0execctrlFieldStatusnEnumIrq_prevpio Index 0-7 of an IRQ flag in the next lower-numbered PIO block
	RegisterSm0execctrlFieldStatusnEnumIrq_prevpio RegisterSm0execctrlFieldStatus_nEnumType = 0x8

	// RegisterSm0execctrlFieldStatusnEnumIrq_nextpio Index 0-7 of an IRQ flag in the next higher-numbered PIO block
	RegisterSm0execctrlFieldStatusnEnumIrq_nextpio RegisterSm0execctrlFieldStatus_nEnumType = 0x10

	RegisterSm0execctrlFieldStatusnShift = 0
	RegisterSm0execctrlFieldStatusnMask  = 0x1f
)

// GetStatusn Comparison level or IRQ index for the MOV x, STATUS instruction. If STATUS_SEL is TXLEVEL or RXLEVEL, then values of STATUS_N greater than the current FIFO depth are reserved, and have undefined behaviour.
func (r *RegisterSm0execctrlType) GetStatusn() RegisterSm0execctrlFieldStatus_nEnumType {
	return RegisterSm0execctrlFieldStatus_nEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSm0execctrlFieldStatusnMask) >> RegisterSm0execctrlFieldStatusnShift)
}

// SetStatusn Comparison level or IRQ index for the MOV x, STATUS instruction. If STATUS_SEL is TXLEVEL or RXLEVEL, then values of STATUS_N greater than the current FIFO depth are reserved, and have undefined behaviour.
func (r *RegisterSm0execctrlType) SetStatusn(value RegisterSm0execctrlFieldStatus_nEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm0execctrlFieldStatusnMask)|(uint32(value)<<RegisterSm0execctrlFieldStatusnShift))
}

type RegisterSm0execctrlFieldStatus_selEnumType uint8

const (
	// RegisterSm0execctrlFieldStatusselEnumTxlevel All-ones if TX FIFO level < N, otherwise all-zeroes
	RegisterSm0execctrlFieldStatusselEnumTxlevel RegisterSm0execctrlFieldStatus_selEnumType = 0x0

	// RegisterSm0execctrlFieldStatusselEnumRxlevel All-ones if RX FIFO level < N, otherwise all-zeroes
	RegisterSm0execctrlFieldStatusselEnumRxlevel RegisterSm0execctrlFieldStatus_selEnumType = 0x1

	// RegisterSm0execctrlFieldStatusselEnumIrq All-ones if the indexed IRQ flag is raised, otherwise all-zeroes
	RegisterSm0execctrlFieldStatusselEnumIrq RegisterSm0execctrlFieldStatus_selEnumType = 0x2

	RegisterSm0execctrlFieldStatusselShift = 5
	RegisterSm0execctrlFieldStatusselMask  = 0x60
)

// GetStatussel Comparison used for the MOV x, STATUS instruction.
func (r *RegisterSm0execctrlType) GetStatussel() RegisterSm0execctrlFieldStatus_selEnumType {
	return RegisterSm0execctrlFieldStatus_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSm0execctrlFieldStatusselMask) >> RegisterSm0execctrlFieldStatusselShift)
}

// SetStatussel Comparison used for the MOV x, STATUS instruction.
func (r *RegisterSm0execctrlType) SetStatussel(value RegisterSm0execctrlFieldStatus_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm0execctrlFieldStatusselMask)|(uint32(value)<<RegisterSm0execctrlFieldStatusselShift))
}

const (
	RegisterSm0execctrlFieldWrapbottomShift = 7
	RegisterSm0execctrlFieldWrapbottomMask  = 0xf80
)

// GetWrapbottom After reaching wrap_top, execution is wrapped to this address.
func (r *RegisterSm0execctrlType) GetWrapbottom() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm0execctrlFieldWrapbottomMask) >> RegisterSm0execctrlFieldWrapbottomShift)
}

// SetWrapbottom After reaching wrap_top, execution is wrapped to this address.
func (r *RegisterSm0execctrlType) SetWrapbottom(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm0execctrlFieldWrapbottomMask)|(uint32(value)<<RegisterSm0execctrlFieldWrapbottomShift))
}

const (
	RegisterSm0execctrlFieldWraptopShift = 12
	RegisterSm0execctrlFieldWraptopMask  = 0x1f000
)

// GetWraptop After reaching this address, execution is wrapped to wrap_bottom. If the instruction is a jump, and the jump condition is true, the jump takes priority.
func (r *RegisterSm0execctrlType) GetWraptop() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm0execctrlFieldWraptopMask) >> RegisterSm0execctrlFieldWraptopShift)
}

// SetWraptop After reaching this address, execution is wrapped to wrap_bottom. If the instruction is a jump, and the jump condition is true, the jump takes priority.
func (r *RegisterSm0execctrlType) SetWraptop(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm0execctrlFieldWraptopMask)|(uint32(value)<<RegisterSm0execctrlFieldWraptopShift))
}

const (
	RegisterSm0execctrlFieldOutstickyShift = 17
	RegisterSm0execctrlFieldOutstickyMask  = 0x20000
)

// GetOutsticky Continuously assert the most recent OUT/SET to the pins
func (r *RegisterSm0execctrlType) GetOutsticky() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm0execctrlFieldOutstickyMask) != 0
}

// SetOutsticky Continuously assert the most recent OUT/SET to the pins
func (r *RegisterSm0execctrlType) SetOutsticky(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm0execctrlFieldOutstickyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm0execctrlFieldOutstickyMask)
	}
}

const (
	RegisterSm0execctrlFieldInlineoutenShift = 18
	RegisterSm0execctrlFieldInlineoutenMask  = 0x40000
)

// GetInlineouten If 1, use a bit of OUT data as an auxiliary write enable When used in conjunction with OUT_STICKY, writes with an enable of 0 will deassert the latest pin write. This can create useful masking/override behaviour due to the priority ordering of state machine pin writes (SM0 < SM1 < ...)
func (r *RegisterSm0execctrlType) GetInlineouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm0execctrlFieldInlineoutenMask) != 0
}

// SetInlineouten If 1, use a bit of OUT data as an auxiliary write enable When used in conjunction with OUT_STICKY, writes with an enable of 0 will deassert the latest pin write. This can create useful masking/override behaviour due to the priority ordering of state machine pin writes (SM0 < SM1 < ...)
func (r *RegisterSm0execctrlType) SetInlineouten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm0execctrlFieldInlineoutenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm0execctrlFieldInlineoutenMask)
	}
}

const (
	RegisterSm0execctrlFieldOutenselShift = 19
	RegisterSm0execctrlFieldOutenselMask  = 0xf80000
)

// GetOutensel Which data bit to use for inline OUT enable
func (r *RegisterSm0execctrlType) GetOutensel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm0execctrlFieldOutenselMask) >> RegisterSm0execctrlFieldOutenselShift)
}

// SetOutensel Which data bit to use for inline OUT enable
func (r *RegisterSm0execctrlType) SetOutensel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm0execctrlFieldOutenselMask)|(uint32(value)<<RegisterSm0execctrlFieldOutenselShift))
}

const (
	RegisterSm0execctrlFieldJmppinShift = 24
	RegisterSm0execctrlFieldJmppinMask  = 0x1f000000
)

// GetJmppin The GPIO number to use as condition for JMP PIN. Unaffected by input mapping.
func (r *RegisterSm0execctrlType) GetJmppin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm0execctrlFieldJmppinMask) >> RegisterSm0execctrlFieldJmppinShift)
}

// SetJmppin The GPIO number to use as condition for JMP PIN. Unaffected by input mapping.
func (r *RegisterSm0execctrlType) SetJmppin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm0execctrlFieldJmppinMask)|(uint32(value)<<RegisterSm0execctrlFieldJmppinShift))
}

const (
	RegisterSm0execctrlFieldSidepindirShift = 29
	RegisterSm0execctrlFieldSidepindirMask  = 0x20000000
)

// GetSidepindir If 1, side-set data is asserted to pin directions, instead of pin values
func (r *RegisterSm0execctrlType) GetSidepindir() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm0execctrlFieldSidepindirMask) != 0
}

// SetSidepindir If 1, side-set data is asserted to pin directions, instead of pin values
func (r *RegisterSm0execctrlType) SetSidepindir(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm0execctrlFieldSidepindirMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm0execctrlFieldSidepindirMask)
	}
}

const (
	RegisterSm0execctrlFieldSideenShift = 30
	RegisterSm0execctrlFieldSideenMask  = 0x40000000
)

// GetSideen If 1, the MSB of the Delay/Side-set instruction field is used as side-set enable, rather than a side-set data bit. This allows instructions to perform side-set optionally, rather than on every instruction, but the maximum possible side-set width is reduced from 5 to 4. Note that the value of PINCTRL_SIDESET_COUNT is inclusive of this enable bit.
func (r *RegisterSm0execctrlType) GetSideen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm0execctrlFieldSideenMask) != 0
}

// SetSideen If 1, the MSB of the Delay/Side-set instruction field is used as side-set enable, rather than a side-set data bit. This allows instructions to perform side-set optionally, rather than on every instruction, but the maximum possible side-set width is reduced from 5 to 4. Note that the value of PINCTRL_SIDESET_COUNT is inclusive of this enable bit.
func (r *RegisterSm0execctrlType) SetSideen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm0execctrlFieldSideenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm0execctrlFieldSideenMask)
	}
}

const (
	RegisterSm0execctrlFieldExecstalledShift = 31
	RegisterSm0execctrlFieldExecstalledMask  = 0x80000000
)

// GetExecstalled If 1, an instruction written to SMx_INSTR is stalled, and latched by the state machine. Will clear to 0 once this instruction completes.
func (r *RegisterSm0execctrlType) GetExecstalled() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm0execctrlFieldExecstalledMask) != 0
}

// RegisterSm0shiftctrlType Control behaviour of the input/output shift registers for state machine 0
type RegisterSm0shiftctrlType uint32

func (r *RegisterSm0shiftctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSm0shiftctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSm0shiftctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSm0shiftctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSm0shiftctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSm0shiftctrlFieldIncountShift = 0
	RegisterSm0shiftctrlFieldIncountMask  = 0x1f
)

// GetIncount Set the number of pins which are not masked to 0 when read by an IN PINS, WAIT PIN or MOV x, PINS instruction. For example, an IN_COUNT of 5 means that the 5 LSBs of the IN pin group are visible (bits 4:0), but the remaining 27 MSBs are masked to 0. A count of 32 is encoded with a field value of 0, so the default behaviour is to not perform any masking. Note this masking is applied in addition to the masking usually performed by the IN instruction. This is mainly useful for the MOV x, PINS instruction, which otherwise has no way of masking pins.
func (r *RegisterSm0shiftctrlType) GetIncount() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm0shiftctrlFieldIncountMask) >> RegisterSm0shiftctrlFieldIncountShift)
}

// SetIncount Set the number of pins which are not masked to 0 when read by an IN PINS, WAIT PIN or MOV x, PINS instruction. For example, an IN_COUNT of 5 means that the 5 LSBs of the IN pin group are visible (bits 4:0), but the remaining 27 MSBs are masked to 0. A count of 32 is encoded with a field value of 0, so the default behaviour is to not perform any masking. Note this masking is applied in addition to the masking usually performed by the IN instruction. This is mainly useful for the MOV x, PINS instruction, which otherwise has no way of masking pins.
func (r *RegisterSm0shiftctrlType) SetIncount(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm0shiftctrlFieldIncountMask)|(uint32(value)<<RegisterSm0shiftctrlFieldIncountShift))
}

const (
	RegisterSm0shiftctrlFieldFjoinrxgetShift = 14
	RegisterSm0shiftctrlFieldFjoinrxgetMask  = 0x4000
)

// GetFjoinrxget If 1, disable this state machine's RX FIFO, make its storage available for random read access by the state machine (using the `get` instruction) and, unless FJOIN_RX_PUT is also set, random write access by the processor (through the RXFx_PUTGETy registers). If FJOIN_RX_PUT and FJOIN_RX_GET are both set, then the RX FIFO's registers can be randomly read/written by the state machine, but are completely inaccessible to the processor. Setting this bit will clear the FJOIN_TX and FJOIN_RX bits.
func (r *RegisterSm0shiftctrlType) GetFjoinrxget() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm0shiftctrlFieldFjoinrxgetMask) != 0
}

// SetFjoinrxget If 1, disable this state machine's RX FIFO, make its storage available for random read access by the state machine (using the `get` instruction) and, unless FJOIN_RX_PUT is also set, random write access by the processor (through the RXFx_PUTGETy registers). If FJOIN_RX_PUT and FJOIN_RX_GET are both set, then the RX FIFO's registers can be randomly read/written by the state machine, but are completely inaccessible to the processor. Setting this bit will clear the FJOIN_TX and FJOIN_RX bits.
func (r *RegisterSm0shiftctrlType) SetFjoinrxget(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm0shiftctrlFieldFjoinrxgetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm0shiftctrlFieldFjoinrxgetMask)
	}
}

const (
	RegisterSm0shiftctrlFieldFjoinrxputShift = 15
	RegisterSm0shiftctrlFieldFjoinrxputMask  = 0x8000
)

// GetFjoinrxput If 1, disable this state machine's RX FIFO, make its storage available for random write access by the state machine (using the `put` instruction) and, unless FJOIN_RX_GET is also set, random read access by the processor (through the RXFx_PUTGETy registers). If FJOIN_RX_PUT and FJOIN_RX_GET are both set, then the RX FIFO's registers can be randomly read/written by the state machine, but are completely inaccessible to the processor. Setting this bit will clear the FJOIN_TX and FJOIN_RX bits.
func (r *RegisterSm0shiftctrlType) GetFjoinrxput() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm0shiftctrlFieldFjoinrxputMask) != 0
}

// SetFjoinrxput If 1, disable this state machine's RX FIFO, make its storage available for random write access by the state machine (using the `put` instruction) and, unless FJOIN_RX_GET is also set, random read access by the processor (through the RXFx_PUTGETy registers). If FJOIN_RX_PUT and FJOIN_RX_GET are both set, then the RX FIFO's registers can be randomly read/written by the state machine, but are completely inaccessible to the processor. Setting this bit will clear the FJOIN_TX and FJOIN_RX bits.
func (r *RegisterSm0shiftctrlType) SetFjoinrxput(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm0shiftctrlFieldFjoinrxputMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm0shiftctrlFieldFjoinrxputMask)
	}
}

const (
	RegisterSm0shiftctrlFieldAutopushShift = 16
	RegisterSm0shiftctrlFieldAutopushMask  = 0x10000
)

// GetAutopush Push automatically when the input shift register is filled, i.e. on an IN instruction which causes the input shift counter to reach or exceed PUSH_THRESH.
func (r *RegisterSm0shiftctrlType) GetAutopush() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm0shiftctrlFieldAutopushMask) != 0
}

// SetAutopush Push automatically when the input shift register is filled, i.e. on an IN instruction which causes the input shift counter to reach or exceed PUSH_THRESH.
func (r *RegisterSm0shiftctrlType) SetAutopush(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm0shiftctrlFieldAutopushMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm0shiftctrlFieldAutopushMask)
	}
}

const (
	RegisterSm0shiftctrlFieldAutopullShift = 17
	RegisterSm0shiftctrlFieldAutopullMask  = 0x20000
)

// GetAutopull Pull automatically when the output shift register is emptied, i.e. on or following an OUT instruction which causes the output shift counter to reach or exceed PULL_THRESH.
func (r *RegisterSm0shiftctrlType) GetAutopull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm0shiftctrlFieldAutopullMask) != 0
}

// SetAutopull Pull automatically when the output shift register is emptied, i.e. on or following an OUT instruction which causes the output shift counter to reach or exceed PULL_THRESH.
func (r *RegisterSm0shiftctrlType) SetAutopull(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm0shiftctrlFieldAutopullMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm0shiftctrlFieldAutopullMask)
	}
}

const (
	RegisterSm0shiftctrlFieldInshiftdirShift = 18
	RegisterSm0shiftctrlFieldInshiftdirMask  = 0x40000
)

// GetInshiftdir 1 = shift input shift register to right (data enters from left). 0 = to left.
func (r *RegisterSm0shiftctrlType) GetInshiftdir() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm0shiftctrlFieldInshiftdirMask) != 0
}

// SetInshiftdir 1 = shift input shift register to right (data enters from left). 0 = to left.
func (r *RegisterSm0shiftctrlType) SetInshiftdir(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm0shiftctrlFieldInshiftdirMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm0shiftctrlFieldInshiftdirMask)
	}
}

const (
	RegisterSm0shiftctrlFieldOutshiftdirShift = 19
	RegisterSm0shiftctrlFieldOutshiftdirMask  = 0x80000
)

// GetOutshiftdir 1 = shift out of output shift register to right. 0 = to left.
func (r *RegisterSm0shiftctrlType) GetOutshiftdir() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm0shiftctrlFieldOutshiftdirMask) != 0
}

// SetOutshiftdir 1 = shift out of output shift register to right. 0 = to left.
func (r *RegisterSm0shiftctrlType) SetOutshiftdir(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm0shiftctrlFieldOutshiftdirMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm0shiftctrlFieldOutshiftdirMask)
	}
}

const (
	RegisterSm0shiftctrlFieldPushthreshShift = 20
	RegisterSm0shiftctrlFieldPushthreshMask  = 0x1f00000
)

// GetPushthresh Number of bits shifted into ISR before autopush, or conditional push (PUSH IFFULL), will take place. Write 0 for value of 32.
func (r *RegisterSm0shiftctrlType) GetPushthresh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm0shiftctrlFieldPushthreshMask) >> RegisterSm0shiftctrlFieldPushthreshShift)
}

// SetPushthresh Number of bits shifted into ISR before autopush, or conditional push (PUSH IFFULL), will take place. Write 0 for value of 32.
func (r *RegisterSm0shiftctrlType) SetPushthresh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm0shiftctrlFieldPushthreshMask)|(uint32(value)<<RegisterSm0shiftctrlFieldPushthreshShift))
}

const (
	RegisterSm0shiftctrlFieldPullthreshShift = 25
	RegisterSm0shiftctrlFieldPullthreshMask  = 0x3e000000
)

// GetPullthresh Number of bits shifted out of OSR before autopull, or conditional pull (PULL IFEMPTY), will take place. Write 0 for value of 32.
func (r *RegisterSm0shiftctrlType) GetPullthresh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm0shiftctrlFieldPullthreshMask) >> RegisterSm0shiftctrlFieldPullthreshShift)
}

// SetPullthresh Number of bits shifted out of OSR before autopull, or conditional pull (PULL IFEMPTY), will take place. Write 0 for value of 32.
func (r *RegisterSm0shiftctrlType) SetPullthresh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm0shiftctrlFieldPullthreshMask)|(uint32(value)<<RegisterSm0shiftctrlFieldPullthreshShift))
}

const (
	RegisterSm0shiftctrlFieldFjointxShift = 30
	RegisterSm0shiftctrlFieldFjointxMask  = 0x40000000
)

// GetFjointx When 1, TX FIFO steals the RX FIFO's storage, and becomes twice as deep. RX FIFO is disabled as a result (always reads as both full and empty). FIFOs are flushed when this bit is changed.
func (r *RegisterSm0shiftctrlType) GetFjointx() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm0shiftctrlFieldFjointxMask) != 0
}

// SetFjointx When 1, TX FIFO steals the RX FIFO's storage, and becomes twice as deep. RX FIFO is disabled as a result (always reads as both full and empty). FIFOs are flushed when this bit is changed.
func (r *RegisterSm0shiftctrlType) SetFjointx(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm0shiftctrlFieldFjointxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm0shiftctrlFieldFjointxMask)
	}
}

const (
	RegisterSm0shiftctrlFieldFjoinrxShift = 31
	RegisterSm0shiftctrlFieldFjoinrxMask  = 0x80000000
)

// GetFjoinrx When 1, RX FIFO steals the TX FIFO's storage, and becomes twice as deep. TX FIFO is disabled as a result (always reads as both full and empty). FIFOs are flushed when this bit is changed.
func (r *RegisterSm0shiftctrlType) GetFjoinrx() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm0shiftctrlFieldFjoinrxMask) != 0
}

// SetFjoinrx When 1, RX FIFO steals the TX FIFO's storage, and becomes twice as deep. TX FIFO is disabled as a result (always reads as both full and empty). FIFOs are flushed when this bit is changed.
func (r *RegisterSm0shiftctrlType) SetFjoinrx(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm0shiftctrlFieldFjoinrxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm0shiftctrlFieldFjoinrxMask)
	}
}

// RegisterSm0addrType Current instruction address of state machine 0
type RegisterSm0addrType uint32

func (r *RegisterSm0addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSm0addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSm0addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSm0addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSm0addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSm0addrFieldSm0addrShift = 0
	RegisterSm0addrFieldSm0addrMask  = 0x1f
)

func (r *RegisterSm0addrType) GetSm0addr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm0addrFieldSm0addrMask) >> RegisterSm0addrFieldSm0addrShift)
}

// RegisterSm0instrType Read to see the instruction currently addressed by state machine 0's program counter Write to execute an instruction immediately (including jumps) and then resume execution.
type RegisterSm0instrType uint32

func (r *RegisterSm0instrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSm0instrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSm0instrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSm0instrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSm0instrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSm0instrFieldSm0instrShift = 0
	RegisterSm0instrFieldSm0instrMask  = 0xffff
)

func (r *RegisterSm0instrType) GetSm0instr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSm0instrFieldSm0instrMask) >> RegisterSm0instrFieldSm0instrShift)
}

func (r *RegisterSm0instrType) SetSm0instr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm0instrFieldSm0instrMask)|(uint32(value)<<RegisterSm0instrFieldSm0instrShift))
}

// RegisterSm0pinctrlType State machine pin control
type RegisterSm0pinctrlType uint32

func (r *RegisterSm0pinctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSm0pinctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSm0pinctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSm0pinctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSm0pinctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSm0pinctrlFieldOutbaseShift = 0
	RegisterSm0pinctrlFieldOutbaseMask  = 0x1f
)

// GetOutbase The lowest-numbered pin that will be affected by an OUT PINS, OUT PINDIRS or MOV PINS instruction. The data written to this pin will always be the least-significant bit of the OUT or MOV data.
func (r *RegisterSm0pinctrlType) GetOutbase() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm0pinctrlFieldOutbaseMask) >> RegisterSm0pinctrlFieldOutbaseShift)
}

// SetOutbase The lowest-numbered pin that will be affected by an OUT PINS, OUT PINDIRS or MOV PINS instruction. The data written to this pin will always be the least-significant bit of the OUT or MOV data.
func (r *RegisterSm0pinctrlType) SetOutbase(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm0pinctrlFieldOutbaseMask)|(uint32(value)<<RegisterSm0pinctrlFieldOutbaseShift))
}

const (
	RegisterSm0pinctrlFieldSetbaseShift = 5
	RegisterSm0pinctrlFieldSetbaseMask  = 0x3e0
)

// GetSetbase The lowest-numbered pin that will be affected by a SET PINS or SET PINDIRS instruction. The data written to this pin is the least-significant bit of the SET data.
func (r *RegisterSm0pinctrlType) GetSetbase() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm0pinctrlFieldSetbaseMask) >> RegisterSm0pinctrlFieldSetbaseShift)
}

// SetSetbase The lowest-numbered pin that will be affected by a SET PINS or SET PINDIRS instruction. The data written to this pin is the least-significant bit of the SET data.
func (r *RegisterSm0pinctrlType) SetSetbase(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm0pinctrlFieldSetbaseMask)|(uint32(value)<<RegisterSm0pinctrlFieldSetbaseShift))
}

const (
	RegisterSm0pinctrlFieldSidesetbaseShift = 10
	RegisterSm0pinctrlFieldSidesetbaseMask  = 0x7c00
)

// GetSidesetbase The lowest-numbered pin that will be affected by a side-set operation. The MSBs of an instruction's side-set/delay field (up to 5, determined by SIDESET_COUNT) are used for side-set data, with the remaining LSBs used for delay. The least-significant bit of the side-set portion is the bit written to this pin, with more-significant bits written to higher-numbered pins.
func (r *RegisterSm0pinctrlType) GetSidesetbase() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm0pinctrlFieldSidesetbaseMask) >> RegisterSm0pinctrlFieldSidesetbaseShift)
}

// SetSidesetbase The lowest-numbered pin that will be affected by a side-set operation. The MSBs of an instruction's side-set/delay field (up to 5, determined by SIDESET_COUNT) are used for side-set data, with the remaining LSBs used for delay. The least-significant bit of the side-set portion is the bit written to this pin, with more-significant bits written to higher-numbered pins.
func (r *RegisterSm0pinctrlType) SetSidesetbase(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm0pinctrlFieldSidesetbaseMask)|(uint32(value)<<RegisterSm0pinctrlFieldSidesetbaseShift))
}

const (
	RegisterSm0pinctrlFieldInbaseShift = 15
	RegisterSm0pinctrlFieldInbaseMask  = 0xf8000
)

// GetInbase The pin which is mapped to the least-significant bit of a state machine's IN data bus. Higher-numbered pins are mapped to consecutively more-significant data bits, with a modulo of 32 applied to pin number.
func (r *RegisterSm0pinctrlType) GetInbase() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm0pinctrlFieldInbaseMask) >> RegisterSm0pinctrlFieldInbaseShift)
}

// SetInbase The pin which is mapped to the least-significant bit of a state machine's IN data bus. Higher-numbered pins are mapped to consecutively more-significant data bits, with a modulo of 32 applied to pin number.
func (r *RegisterSm0pinctrlType) SetInbase(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm0pinctrlFieldInbaseMask)|(uint32(value)<<RegisterSm0pinctrlFieldInbaseShift))
}

const (
	RegisterSm0pinctrlFieldOutcountShift = 20
	RegisterSm0pinctrlFieldOutcountMask  = 0x3f00000
)

// GetOutcount The number of pins asserted by an OUT PINS, OUT PINDIRS or MOV PINS instruction. In the range 0 to 32 inclusive.
func (r *RegisterSm0pinctrlType) GetOutcount() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm0pinctrlFieldOutcountMask) >> RegisterSm0pinctrlFieldOutcountShift)
}

// SetOutcount The number of pins asserted by an OUT PINS, OUT PINDIRS or MOV PINS instruction. In the range 0 to 32 inclusive.
func (r *RegisterSm0pinctrlType) SetOutcount(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm0pinctrlFieldOutcountMask)|(uint32(value)<<RegisterSm0pinctrlFieldOutcountShift))
}

const (
	RegisterSm0pinctrlFieldSetcountShift = 26
	RegisterSm0pinctrlFieldSetcountMask  = 0x1c000000
)

// GetSetcount The number of pins asserted by a SET. In the range 0 to 5 inclusive.
func (r *RegisterSm0pinctrlType) GetSetcount() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm0pinctrlFieldSetcountMask) >> RegisterSm0pinctrlFieldSetcountShift)
}

// SetSetcount The number of pins asserted by a SET. In the range 0 to 5 inclusive.
func (r *RegisterSm0pinctrlType) SetSetcount(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm0pinctrlFieldSetcountMask)|(uint32(value)<<RegisterSm0pinctrlFieldSetcountShift))
}

const (
	RegisterSm0pinctrlFieldSidesetcountShift = 29
	RegisterSm0pinctrlFieldSidesetcountMask  = 0xe0000000
)

// GetSidesetcount The number of MSBs of the Delay/Side-set instruction field which are used for side-set. Inclusive of the enable bit, if present. Minimum of 0 (all delay bits, no side-set) and maximum of 5 (all side-set, no delay).
func (r *RegisterSm0pinctrlType) GetSidesetcount() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm0pinctrlFieldSidesetcountMask) >> RegisterSm0pinctrlFieldSidesetcountShift)
}

// SetSidesetcount The number of MSBs of the Delay/Side-set instruction field which are used for side-set. Inclusive of the enable bit, if present. Minimum of 0 (all delay bits, no side-set) and maximum of 5 (all side-set, no delay).
func (r *RegisterSm0pinctrlType) SetSidesetcount(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm0pinctrlFieldSidesetcountMask)|(uint32(value)<<RegisterSm0pinctrlFieldSidesetcountShift))
}

// RegisterSm1clkdivType Clock divisor register for state machine 1 Frequency = clock freq / (CLKDIV_INT + CLKDIV_FRAC / 256)
type RegisterSm1clkdivType uint32

func (r *RegisterSm1clkdivType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSm1clkdivType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSm1clkdivType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSm1clkdivType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSm1clkdivType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSm1clkdivFieldFracShift = 8
	RegisterSm1clkdivFieldFracMask  = 0xff00
)

// GetFrac Fractional part of clock divisor
func (r *RegisterSm1clkdivType) GetFrac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm1clkdivFieldFracMask) >> RegisterSm1clkdivFieldFracShift)
}

// SetFrac Fractional part of clock divisor
func (r *RegisterSm1clkdivType) SetFrac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm1clkdivFieldFracMask)|(uint32(value)<<RegisterSm1clkdivFieldFracShift))
}

const (
	RegisterSm1clkdivFieldIntShift = 16
	RegisterSm1clkdivFieldIntMask  = 0xffff0000
)

// GetInt Effective frequency is sysclk/(int + frac/256). Value of 0 is interpreted as 65536. If INT is 0, FRAC must also be 0.
func (r *RegisterSm1clkdivType) GetInt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSm1clkdivFieldIntMask) >> RegisterSm1clkdivFieldIntShift)
}

// SetInt Effective frequency is sysclk/(int + frac/256). Value of 0 is interpreted as 65536. If INT is 0, FRAC must also be 0.
func (r *RegisterSm1clkdivType) SetInt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm1clkdivFieldIntMask)|(uint32(value)<<RegisterSm1clkdivFieldIntShift))
}

// RegisterSm1execctrlType Execution/behavioural settings for state machine 1
type RegisterSm1execctrlType uint32

func (r *RegisterSm1execctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSm1execctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSm1execctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSm1execctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSm1execctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSm1execctrlFieldStatus_nEnumType uint8

const (
	// RegisterSm1execctrlFieldStatusnEnumIrq Index 0-7 of an IRQ flag in this PIO block
	RegisterSm1execctrlFieldStatusnEnumIrq RegisterSm1execctrlFieldStatus_nEnumType = 0x0

	// RegisterSm1execctrlFieldStatusnEnumIrq_prevpio Index 0-7 of an IRQ flag in the next lower-numbered PIO block
	RegisterSm1execctrlFieldStatusnEnumIrq_prevpio RegisterSm1execctrlFieldStatus_nEnumType = 0x8

	// RegisterSm1execctrlFieldStatusnEnumIrq_nextpio Index 0-7 of an IRQ flag in the next higher-numbered PIO block
	RegisterSm1execctrlFieldStatusnEnumIrq_nextpio RegisterSm1execctrlFieldStatus_nEnumType = 0x10

	RegisterSm1execctrlFieldStatusnShift = 0
	RegisterSm1execctrlFieldStatusnMask  = 0x1f
)

// GetStatusn Comparison level or IRQ index for the MOV x, STATUS instruction. If STATUS_SEL is TXLEVEL or RXLEVEL, then values of STATUS_N greater than the current FIFO depth are reserved, and have undefined behaviour.
func (r *RegisterSm1execctrlType) GetStatusn() RegisterSm1execctrlFieldStatus_nEnumType {
	return RegisterSm1execctrlFieldStatus_nEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSm1execctrlFieldStatusnMask) >> RegisterSm1execctrlFieldStatusnShift)
}

// SetStatusn Comparison level or IRQ index for the MOV x, STATUS instruction. If STATUS_SEL is TXLEVEL or RXLEVEL, then values of STATUS_N greater than the current FIFO depth are reserved, and have undefined behaviour.
func (r *RegisterSm1execctrlType) SetStatusn(value RegisterSm1execctrlFieldStatus_nEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm1execctrlFieldStatusnMask)|(uint32(value)<<RegisterSm1execctrlFieldStatusnShift))
}

type RegisterSm1execctrlFieldStatus_selEnumType uint8

const (
	// RegisterSm1execctrlFieldStatusselEnumTxlevel All-ones if TX FIFO level < N, otherwise all-zeroes
	RegisterSm1execctrlFieldStatusselEnumTxlevel RegisterSm1execctrlFieldStatus_selEnumType = 0x0

	// RegisterSm1execctrlFieldStatusselEnumRxlevel All-ones if RX FIFO level < N, otherwise all-zeroes
	RegisterSm1execctrlFieldStatusselEnumRxlevel RegisterSm1execctrlFieldStatus_selEnumType = 0x1

	// RegisterSm1execctrlFieldStatusselEnumIrq All-ones if the indexed IRQ flag is raised, otherwise all-zeroes
	RegisterSm1execctrlFieldStatusselEnumIrq RegisterSm1execctrlFieldStatus_selEnumType = 0x2

	RegisterSm1execctrlFieldStatusselShift = 5
	RegisterSm1execctrlFieldStatusselMask  = 0x60
)

// GetStatussel Comparison used for the MOV x, STATUS instruction.
func (r *RegisterSm1execctrlType) GetStatussel() RegisterSm1execctrlFieldStatus_selEnumType {
	return RegisterSm1execctrlFieldStatus_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSm1execctrlFieldStatusselMask) >> RegisterSm1execctrlFieldStatusselShift)
}

// SetStatussel Comparison used for the MOV x, STATUS instruction.
func (r *RegisterSm1execctrlType) SetStatussel(value RegisterSm1execctrlFieldStatus_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm1execctrlFieldStatusselMask)|(uint32(value)<<RegisterSm1execctrlFieldStatusselShift))
}

const (
	RegisterSm1execctrlFieldWrapbottomShift = 7
	RegisterSm1execctrlFieldWrapbottomMask  = 0xf80
)

// GetWrapbottom After reaching wrap_top, execution is wrapped to this address.
func (r *RegisterSm1execctrlType) GetWrapbottom() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm1execctrlFieldWrapbottomMask) >> RegisterSm1execctrlFieldWrapbottomShift)
}

// SetWrapbottom After reaching wrap_top, execution is wrapped to this address.
func (r *RegisterSm1execctrlType) SetWrapbottom(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm1execctrlFieldWrapbottomMask)|(uint32(value)<<RegisterSm1execctrlFieldWrapbottomShift))
}

const (
	RegisterSm1execctrlFieldWraptopShift = 12
	RegisterSm1execctrlFieldWraptopMask  = 0x1f000
)

// GetWraptop After reaching this address, execution is wrapped to wrap_bottom. If the instruction is a jump, and the jump condition is true, the jump takes priority.
func (r *RegisterSm1execctrlType) GetWraptop() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm1execctrlFieldWraptopMask) >> RegisterSm1execctrlFieldWraptopShift)
}

// SetWraptop After reaching this address, execution is wrapped to wrap_bottom. If the instruction is a jump, and the jump condition is true, the jump takes priority.
func (r *RegisterSm1execctrlType) SetWraptop(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm1execctrlFieldWraptopMask)|(uint32(value)<<RegisterSm1execctrlFieldWraptopShift))
}

const (
	RegisterSm1execctrlFieldOutstickyShift = 17
	RegisterSm1execctrlFieldOutstickyMask  = 0x20000
)

// GetOutsticky Continuously assert the most recent OUT/SET to the pins
func (r *RegisterSm1execctrlType) GetOutsticky() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm1execctrlFieldOutstickyMask) != 0
}

// SetOutsticky Continuously assert the most recent OUT/SET to the pins
func (r *RegisterSm1execctrlType) SetOutsticky(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm1execctrlFieldOutstickyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm1execctrlFieldOutstickyMask)
	}
}

const (
	RegisterSm1execctrlFieldInlineoutenShift = 18
	RegisterSm1execctrlFieldInlineoutenMask  = 0x40000
)

// GetInlineouten If 1, use a bit of OUT data as an auxiliary write enable When used in conjunction with OUT_STICKY, writes with an enable of 0 will deassert the latest pin write. This can create useful masking/override behaviour due to the priority ordering of state machine pin writes (SM0 < SM1 < ...)
func (r *RegisterSm1execctrlType) GetInlineouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm1execctrlFieldInlineoutenMask) != 0
}

// SetInlineouten If 1, use a bit of OUT data as an auxiliary write enable When used in conjunction with OUT_STICKY, writes with an enable of 0 will deassert the latest pin write. This can create useful masking/override behaviour due to the priority ordering of state machine pin writes (SM0 < SM1 < ...)
func (r *RegisterSm1execctrlType) SetInlineouten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm1execctrlFieldInlineoutenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm1execctrlFieldInlineoutenMask)
	}
}

const (
	RegisterSm1execctrlFieldOutenselShift = 19
	RegisterSm1execctrlFieldOutenselMask  = 0xf80000
)

// GetOutensel Which data bit to use for inline OUT enable
func (r *RegisterSm1execctrlType) GetOutensel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm1execctrlFieldOutenselMask) >> RegisterSm1execctrlFieldOutenselShift)
}

// SetOutensel Which data bit to use for inline OUT enable
func (r *RegisterSm1execctrlType) SetOutensel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm1execctrlFieldOutenselMask)|(uint32(value)<<RegisterSm1execctrlFieldOutenselShift))
}

const (
	RegisterSm1execctrlFieldJmppinShift = 24
	RegisterSm1execctrlFieldJmppinMask  = 0x1f000000
)

// GetJmppin The GPIO number to use as condition for JMP PIN. Unaffected by input mapping.
func (r *RegisterSm1execctrlType) GetJmppin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm1execctrlFieldJmppinMask) >> RegisterSm1execctrlFieldJmppinShift)
}

// SetJmppin The GPIO number to use as condition for JMP PIN. Unaffected by input mapping.
func (r *RegisterSm1execctrlType) SetJmppin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm1execctrlFieldJmppinMask)|(uint32(value)<<RegisterSm1execctrlFieldJmppinShift))
}

const (
	RegisterSm1execctrlFieldSidepindirShift = 29
	RegisterSm1execctrlFieldSidepindirMask  = 0x20000000
)

// GetSidepindir If 1, side-set data is asserted to pin directions, instead of pin values
func (r *RegisterSm1execctrlType) GetSidepindir() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm1execctrlFieldSidepindirMask) != 0
}

// SetSidepindir If 1, side-set data is asserted to pin directions, instead of pin values
func (r *RegisterSm1execctrlType) SetSidepindir(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm1execctrlFieldSidepindirMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm1execctrlFieldSidepindirMask)
	}
}

const (
	RegisterSm1execctrlFieldSideenShift = 30
	RegisterSm1execctrlFieldSideenMask  = 0x40000000
)

// GetSideen If 1, the MSB of the Delay/Side-set instruction field is used as side-set enable, rather than a side-set data bit. This allows instructions to perform side-set optionally, rather than on every instruction, but the maximum possible side-set width is reduced from 5 to 4. Note that the value of PINCTRL_SIDESET_COUNT is inclusive of this enable bit.
func (r *RegisterSm1execctrlType) GetSideen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm1execctrlFieldSideenMask) != 0
}

// SetSideen If 1, the MSB of the Delay/Side-set instruction field is used as side-set enable, rather than a side-set data bit. This allows instructions to perform side-set optionally, rather than on every instruction, but the maximum possible side-set width is reduced from 5 to 4. Note that the value of PINCTRL_SIDESET_COUNT is inclusive of this enable bit.
func (r *RegisterSm1execctrlType) SetSideen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm1execctrlFieldSideenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm1execctrlFieldSideenMask)
	}
}

const (
	RegisterSm1execctrlFieldExecstalledShift = 31
	RegisterSm1execctrlFieldExecstalledMask  = 0x80000000
)

// GetExecstalled If 1, an instruction written to SMx_INSTR is stalled, and latched by the state machine. Will clear to 0 once this instruction completes.
func (r *RegisterSm1execctrlType) GetExecstalled() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm1execctrlFieldExecstalledMask) != 0
}

// RegisterSm1shiftctrlType Control behaviour of the input/output shift registers for state machine 1
type RegisterSm1shiftctrlType uint32

func (r *RegisterSm1shiftctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSm1shiftctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSm1shiftctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSm1shiftctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSm1shiftctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSm1shiftctrlFieldIncountShift = 0
	RegisterSm1shiftctrlFieldIncountMask  = 0x1f
)

// GetIncount Set the number of pins which are not masked to 0 when read by an IN PINS, WAIT PIN or MOV x, PINS instruction. For example, an IN_COUNT of 5 means that the 5 LSBs of the IN pin group are visible (bits 4:0), but the remaining 27 MSBs are masked to 0. A count of 32 is encoded with a field value of 0, so the default behaviour is to not perform any masking. Note this masking is applied in addition to the masking usually performed by the IN instruction. This is mainly useful for the MOV x, PINS instruction, which otherwise has no way of masking pins.
func (r *RegisterSm1shiftctrlType) GetIncount() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm1shiftctrlFieldIncountMask) >> RegisterSm1shiftctrlFieldIncountShift)
}

// SetIncount Set the number of pins which are not masked to 0 when read by an IN PINS, WAIT PIN or MOV x, PINS instruction. For example, an IN_COUNT of 5 means that the 5 LSBs of the IN pin group are visible (bits 4:0), but the remaining 27 MSBs are masked to 0. A count of 32 is encoded with a field value of 0, so the default behaviour is to not perform any masking. Note this masking is applied in addition to the masking usually performed by the IN instruction. This is mainly useful for the MOV x, PINS instruction, which otherwise has no way of masking pins.
func (r *RegisterSm1shiftctrlType) SetIncount(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm1shiftctrlFieldIncountMask)|(uint32(value)<<RegisterSm1shiftctrlFieldIncountShift))
}

const (
	RegisterSm1shiftctrlFieldFjoinrxgetShift = 14
	RegisterSm1shiftctrlFieldFjoinrxgetMask  = 0x4000
)

// GetFjoinrxget If 1, disable this state machine's RX FIFO, make its storage available for random read access by the state machine (using the `get` instruction) and, unless FJOIN_RX_PUT is also set, random write access by the processor (through the RXFx_PUTGETy registers). If FJOIN_RX_PUT and FJOIN_RX_GET are both set, then the RX FIFO's registers can be randomly read/written by the state machine, but are completely inaccessible to the processor. Setting this bit will clear the FJOIN_TX and FJOIN_RX bits.
func (r *RegisterSm1shiftctrlType) GetFjoinrxget() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm1shiftctrlFieldFjoinrxgetMask) != 0
}

// SetFjoinrxget If 1, disable this state machine's RX FIFO, make its storage available for random read access by the state machine (using the `get` instruction) and, unless FJOIN_RX_PUT is also set, random write access by the processor (through the RXFx_PUTGETy registers). If FJOIN_RX_PUT and FJOIN_RX_GET are both set, then the RX FIFO's registers can be randomly read/written by the state machine, but are completely inaccessible to the processor. Setting this bit will clear the FJOIN_TX and FJOIN_RX bits.
func (r *RegisterSm1shiftctrlType) SetFjoinrxget(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm1shiftctrlFieldFjoinrxgetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm1shiftctrlFieldFjoinrxgetMask)
	}
}

const (
	RegisterSm1shiftctrlFieldFjoinrxputShift = 15
	RegisterSm1shiftctrlFieldFjoinrxputMask  = 0x8000
)

// GetFjoinrxput If 1, disable this state machine's RX FIFO, make its storage available for random write access by the state machine (using the `put` instruction) and, unless FJOIN_RX_GET is also set, random read access by the processor (through the RXFx_PUTGETy registers). If FJOIN_RX_PUT and FJOIN_RX_GET are both set, then the RX FIFO's registers can be randomly read/written by the state machine, but are completely inaccessible to the processor. Setting this bit will clear the FJOIN_TX and FJOIN_RX bits.
func (r *RegisterSm1shiftctrlType) GetFjoinrxput() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm1shiftctrlFieldFjoinrxputMask) != 0
}

// SetFjoinrxput If 1, disable this state machine's RX FIFO, make its storage available for random write access by the state machine (using the `put` instruction) and, unless FJOIN_RX_GET is also set, random read access by the processor (through the RXFx_PUTGETy registers). If FJOIN_RX_PUT and FJOIN_RX_GET are both set, then the RX FIFO's registers can be randomly read/written by the state machine, but are completely inaccessible to the processor. Setting this bit will clear the FJOIN_TX and FJOIN_RX bits.
func (r *RegisterSm1shiftctrlType) SetFjoinrxput(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm1shiftctrlFieldFjoinrxputMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm1shiftctrlFieldFjoinrxputMask)
	}
}

const (
	RegisterSm1shiftctrlFieldAutopushShift = 16
	RegisterSm1shiftctrlFieldAutopushMask  = 0x10000
)

// GetAutopush Push automatically when the input shift register is filled, i.e. on an IN instruction which causes the input shift counter to reach or exceed PUSH_THRESH.
func (r *RegisterSm1shiftctrlType) GetAutopush() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm1shiftctrlFieldAutopushMask) != 0
}

// SetAutopush Push automatically when the input shift register is filled, i.e. on an IN instruction which causes the input shift counter to reach or exceed PUSH_THRESH.
func (r *RegisterSm1shiftctrlType) SetAutopush(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm1shiftctrlFieldAutopushMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm1shiftctrlFieldAutopushMask)
	}
}

const (
	RegisterSm1shiftctrlFieldAutopullShift = 17
	RegisterSm1shiftctrlFieldAutopullMask  = 0x20000
)

// GetAutopull Pull automatically when the output shift register is emptied, i.e. on or following an OUT instruction which causes the output shift counter to reach or exceed PULL_THRESH.
func (r *RegisterSm1shiftctrlType) GetAutopull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm1shiftctrlFieldAutopullMask) != 0
}

// SetAutopull Pull automatically when the output shift register is emptied, i.e. on or following an OUT instruction which causes the output shift counter to reach or exceed PULL_THRESH.
func (r *RegisterSm1shiftctrlType) SetAutopull(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm1shiftctrlFieldAutopullMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm1shiftctrlFieldAutopullMask)
	}
}

const (
	RegisterSm1shiftctrlFieldInshiftdirShift = 18
	RegisterSm1shiftctrlFieldInshiftdirMask  = 0x40000
)

// GetInshiftdir 1 = shift input shift register to right (data enters from left). 0 = to left.
func (r *RegisterSm1shiftctrlType) GetInshiftdir() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm1shiftctrlFieldInshiftdirMask) != 0
}

// SetInshiftdir 1 = shift input shift register to right (data enters from left). 0 = to left.
func (r *RegisterSm1shiftctrlType) SetInshiftdir(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm1shiftctrlFieldInshiftdirMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm1shiftctrlFieldInshiftdirMask)
	}
}

const (
	RegisterSm1shiftctrlFieldOutshiftdirShift = 19
	RegisterSm1shiftctrlFieldOutshiftdirMask  = 0x80000
)

// GetOutshiftdir 1 = shift out of output shift register to right. 0 = to left.
func (r *RegisterSm1shiftctrlType) GetOutshiftdir() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm1shiftctrlFieldOutshiftdirMask) != 0
}

// SetOutshiftdir 1 = shift out of output shift register to right. 0 = to left.
func (r *RegisterSm1shiftctrlType) SetOutshiftdir(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm1shiftctrlFieldOutshiftdirMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm1shiftctrlFieldOutshiftdirMask)
	}
}

const (
	RegisterSm1shiftctrlFieldPushthreshShift = 20
	RegisterSm1shiftctrlFieldPushthreshMask  = 0x1f00000
)

// GetPushthresh Number of bits shifted into ISR before autopush, or conditional push (PUSH IFFULL), will take place. Write 0 for value of 32.
func (r *RegisterSm1shiftctrlType) GetPushthresh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm1shiftctrlFieldPushthreshMask) >> RegisterSm1shiftctrlFieldPushthreshShift)
}

// SetPushthresh Number of bits shifted into ISR before autopush, or conditional push (PUSH IFFULL), will take place. Write 0 for value of 32.
func (r *RegisterSm1shiftctrlType) SetPushthresh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm1shiftctrlFieldPushthreshMask)|(uint32(value)<<RegisterSm1shiftctrlFieldPushthreshShift))
}

const (
	RegisterSm1shiftctrlFieldPullthreshShift = 25
	RegisterSm1shiftctrlFieldPullthreshMask  = 0x3e000000
)

// GetPullthresh Number of bits shifted out of OSR before autopull, or conditional pull (PULL IFEMPTY), will take place. Write 0 for value of 32.
func (r *RegisterSm1shiftctrlType) GetPullthresh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm1shiftctrlFieldPullthreshMask) >> RegisterSm1shiftctrlFieldPullthreshShift)
}

// SetPullthresh Number of bits shifted out of OSR before autopull, or conditional pull (PULL IFEMPTY), will take place. Write 0 for value of 32.
func (r *RegisterSm1shiftctrlType) SetPullthresh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm1shiftctrlFieldPullthreshMask)|(uint32(value)<<RegisterSm1shiftctrlFieldPullthreshShift))
}

const (
	RegisterSm1shiftctrlFieldFjointxShift = 30
	RegisterSm1shiftctrlFieldFjointxMask  = 0x40000000
)

// GetFjointx When 1, TX FIFO steals the RX FIFO's storage, and becomes twice as deep. RX FIFO is disabled as a result (always reads as both full and empty). FIFOs are flushed when this bit is changed.
func (r *RegisterSm1shiftctrlType) GetFjointx() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm1shiftctrlFieldFjointxMask) != 0
}

// SetFjointx When 1, TX FIFO steals the RX FIFO's storage, and becomes twice as deep. RX FIFO is disabled as a result (always reads as both full and empty). FIFOs are flushed when this bit is changed.
func (r *RegisterSm1shiftctrlType) SetFjointx(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm1shiftctrlFieldFjointxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm1shiftctrlFieldFjointxMask)
	}
}

const (
	RegisterSm1shiftctrlFieldFjoinrxShift = 31
	RegisterSm1shiftctrlFieldFjoinrxMask  = 0x80000000
)

// GetFjoinrx When 1, RX FIFO steals the TX FIFO's storage, and becomes twice as deep. TX FIFO is disabled as a result (always reads as both full and empty). FIFOs are flushed when this bit is changed.
func (r *RegisterSm1shiftctrlType) GetFjoinrx() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm1shiftctrlFieldFjoinrxMask) != 0
}

// SetFjoinrx When 1, RX FIFO steals the TX FIFO's storage, and becomes twice as deep. TX FIFO is disabled as a result (always reads as both full and empty). FIFOs are flushed when this bit is changed.
func (r *RegisterSm1shiftctrlType) SetFjoinrx(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm1shiftctrlFieldFjoinrxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm1shiftctrlFieldFjoinrxMask)
	}
}

// RegisterSm1addrType Current instruction address of state machine 1
type RegisterSm1addrType uint32

func (r *RegisterSm1addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSm1addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSm1addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSm1addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSm1addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSm1addrFieldSm1addrShift = 0
	RegisterSm1addrFieldSm1addrMask  = 0x1f
)

func (r *RegisterSm1addrType) GetSm1addr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm1addrFieldSm1addrMask) >> RegisterSm1addrFieldSm1addrShift)
}

// RegisterSm1instrType Read to see the instruction currently addressed by state machine 1's program counter Write to execute an instruction immediately (including jumps) and then resume execution.
type RegisterSm1instrType uint32

func (r *RegisterSm1instrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSm1instrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSm1instrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSm1instrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSm1instrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSm1instrFieldSm1instrShift = 0
	RegisterSm1instrFieldSm1instrMask  = 0xffff
)

func (r *RegisterSm1instrType) GetSm1instr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSm1instrFieldSm1instrMask) >> RegisterSm1instrFieldSm1instrShift)
}

func (r *RegisterSm1instrType) SetSm1instr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm1instrFieldSm1instrMask)|(uint32(value)<<RegisterSm1instrFieldSm1instrShift))
}

// RegisterSm1pinctrlType State machine pin control
type RegisterSm1pinctrlType uint32

func (r *RegisterSm1pinctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSm1pinctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSm1pinctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSm1pinctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSm1pinctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSm1pinctrlFieldOutbaseShift = 0
	RegisterSm1pinctrlFieldOutbaseMask  = 0x1f
)

// GetOutbase The lowest-numbered pin that will be affected by an OUT PINS, OUT PINDIRS or MOV PINS instruction. The data written to this pin will always be the least-significant bit of the OUT or MOV data.
func (r *RegisterSm1pinctrlType) GetOutbase() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm1pinctrlFieldOutbaseMask) >> RegisterSm1pinctrlFieldOutbaseShift)
}

// SetOutbase The lowest-numbered pin that will be affected by an OUT PINS, OUT PINDIRS or MOV PINS instruction. The data written to this pin will always be the least-significant bit of the OUT or MOV data.
func (r *RegisterSm1pinctrlType) SetOutbase(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm1pinctrlFieldOutbaseMask)|(uint32(value)<<RegisterSm1pinctrlFieldOutbaseShift))
}

const (
	RegisterSm1pinctrlFieldSetbaseShift = 5
	RegisterSm1pinctrlFieldSetbaseMask  = 0x3e0
)

// GetSetbase The lowest-numbered pin that will be affected by a SET PINS or SET PINDIRS instruction. The data written to this pin is the least-significant bit of the SET data.
func (r *RegisterSm1pinctrlType) GetSetbase() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm1pinctrlFieldSetbaseMask) >> RegisterSm1pinctrlFieldSetbaseShift)
}

// SetSetbase The lowest-numbered pin that will be affected by a SET PINS or SET PINDIRS instruction. The data written to this pin is the least-significant bit of the SET data.
func (r *RegisterSm1pinctrlType) SetSetbase(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm1pinctrlFieldSetbaseMask)|(uint32(value)<<RegisterSm1pinctrlFieldSetbaseShift))
}

const (
	RegisterSm1pinctrlFieldSidesetbaseShift = 10
	RegisterSm1pinctrlFieldSidesetbaseMask  = 0x7c00
)

// GetSidesetbase The lowest-numbered pin that will be affected by a side-set operation. The MSBs of an instruction's side-set/delay field (up to 5, determined by SIDESET_COUNT) are used for side-set data, with the remaining LSBs used for delay. The least-significant bit of the side-set portion is the bit written to this pin, with more-significant bits written to higher-numbered pins.
func (r *RegisterSm1pinctrlType) GetSidesetbase() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm1pinctrlFieldSidesetbaseMask) >> RegisterSm1pinctrlFieldSidesetbaseShift)
}

// SetSidesetbase The lowest-numbered pin that will be affected by a side-set operation. The MSBs of an instruction's side-set/delay field (up to 5, determined by SIDESET_COUNT) are used for side-set data, with the remaining LSBs used for delay. The least-significant bit of the side-set portion is the bit written to this pin, with more-significant bits written to higher-numbered pins.
func (r *RegisterSm1pinctrlType) SetSidesetbase(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm1pinctrlFieldSidesetbaseMask)|(uint32(value)<<RegisterSm1pinctrlFieldSidesetbaseShift))
}

const (
	RegisterSm1pinctrlFieldInbaseShift = 15
	RegisterSm1pinctrlFieldInbaseMask  = 0xf8000
)

// GetInbase The pin which is mapped to the least-significant bit of a state machine's IN data bus. Higher-numbered pins are mapped to consecutively more-significant data bits, with a modulo of 32 applied to pin number.
func (r *RegisterSm1pinctrlType) GetInbase() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm1pinctrlFieldInbaseMask) >> RegisterSm1pinctrlFieldInbaseShift)
}

// SetInbase The pin which is mapped to the least-significant bit of a state machine's IN data bus. Higher-numbered pins are mapped to consecutively more-significant data bits, with a modulo of 32 applied to pin number.
func (r *RegisterSm1pinctrlType) SetInbase(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm1pinctrlFieldInbaseMask)|(uint32(value)<<RegisterSm1pinctrlFieldInbaseShift))
}

const (
	RegisterSm1pinctrlFieldOutcountShift = 20
	RegisterSm1pinctrlFieldOutcountMask  = 0x3f00000
)

// GetOutcount The number of pins asserted by an OUT PINS, OUT PINDIRS or MOV PINS instruction. In the range 0 to 32 inclusive.
func (r *RegisterSm1pinctrlType) GetOutcount() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm1pinctrlFieldOutcountMask) >> RegisterSm1pinctrlFieldOutcountShift)
}

// SetOutcount The number of pins asserted by an OUT PINS, OUT PINDIRS or MOV PINS instruction. In the range 0 to 32 inclusive.
func (r *RegisterSm1pinctrlType) SetOutcount(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm1pinctrlFieldOutcountMask)|(uint32(value)<<RegisterSm1pinctrlFieldOutcountShift))
}

const (
	RegisterSm1pinctrlFieldSetcountShift = 26
	RegisterSm1pinctrlFieldSetcountMask  = 0x1c000000
)

// GetSetcount The number of pins asserted by a SET. In the range 0 to 5 inclusive.
func (r *RegisterSm1pinctrlType) GetSetcount() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm1pinctrlFieldSetcountMask) >> RegisterSm1pinctrlFieldSetcountShift)
}

// SetSetcount The number of pins asserted by a SET. In the range 0 to 5 inclusive.
func (r *RegisterSm1pinctrlType) SetSetcount(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm1pinctrlFieldSetcountMask)|(uint32(value)<<RegisterSm1pinctrlFieldSetcountShift))
}

const (
	RegisterSm1pinctrlFieldSidesetcountShift = 29
	RegisterSm1pinctrlFieldSidesetcountMask  = 0xe0000000
)

// GetSidesetcount The number of MSBs of the Delay/Side-set instruction field which are used for side-set. Inclusive of the enable bit, if present. Minimum of 0 (all delay bits, no side-set) and maximum of 5 (all side-set, no delay).
func (r *RegisterSm1pinctrlType) GetSidesetcount() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm1pinctrlFieldSidesetcountMask) >> RegisterSm1pinctrlFieldSidesetcountShift)
}

// SetSidesetcount The number of MSBs of the Delay/Side-set instruction field which are used for side-set. Inclusive of the enable bit, if present. Minimum of 0 (all delay bits, no side-set) and maximum of 5 (all side-set, no delay).
func (r *RegisterSm1pinctrlType) SetSidesetcount(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm1pinctrlFieldSidesetcountMask)|(uint32(value)<<RegisterSm1pinctrlFieldSidesetcountShift))
}

// RegisterSm2clkdivType Clock divisor register for state machine 2 Frequency = clock freq / (CLKDIV_INT + CLKDIV_FRAC / 256)
type RegisterSm2clkdivType uint32

func (r *RegisterSm2clkdivType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSm2clkdivType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSm2clkdivType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSm2clkdivType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSm2clkdivType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSm2clkdivFieldFracShift = 8
	RegisterSm2clkdivFieldFracMask  = 0xff00
)

// GetFrac Fractional part of clock divisor
func (r *RegisterSm2clkdivType) GetFrac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm2clkdivFieldFracMask) >> RegisterSm2clkdivFieldFracShift)
}

// SetFrac Fractional part of clock divisor
func (r *RegisterSm2clkdivType) SetFrac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm2clkdivFieldFracMask)|(uint32(value)<<RegisterSm2clkdivFieldFracShift))
}

const (
	RegisterSm2clkdivFieldIntShift = 16
	RegisterSm2clkdivFieldIntMask  = 0xffff0000
)

// GetInt Effective frequency is sysclk/(int + frac/256). Value of 0 is interpreted as 65536. If INT is 0, FRAC must also be 0.
func (r *RegisterSm2clkdivType) GetInt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSm2clkdivFieldIntMask) >> RegisterSm2clkdivFieldIntShift)
}

// SetInt Effective frequency is sysclk/(int + frac/256). Value of 0 is interpreted as 65536. If INT is 0, FRAC must also be 0.
func (r *RegisterSm2clkdivType) SetInt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm2clkdivFieldIntMask)|(uint32(value)<<RegisterSm2clkdivFieldIntShift))
}

// RegisterSm2execctrlType Execution/behavioural settings for state machine 2
type RegisterSm2execctrlType uint32

func (r *RegisterSm2execctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSm2execctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSm2execctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSm2execctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSm2execctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSm2execctrlFieldStatus_nEnumType uint8

const (
	// RegisterSm2execctrlFieldStatusnEnumIrq Index 0-7 of an IRQ flag in this PIO block
	RegisterSm2execctrlFieldStatusnEnumIrq RegisterSm2execctrlFieldStatus_nEnumType = 0x0

	// RegisterSm2execctrlFieldStatusnEnumIrq_prevpio Index 0-7 of an IRQ flag in the next lower-numbered PIO block
	RegisterSm2execctrlFieldStatusnEnumIrq_prevpio RegisterSm2execctrlFieldStatus_nEnumType = 0x8

	// RegisterSm2execctrlFieldStatusnEnumIrq_nextpio Index 0-7 of an IRQ flag in the next higher-numbered PIO block
	RegisterSm2execctrlFieldStatusnEnumIrq_nextpio RegisterSm2execctrlFieldStatus_nEnumType = 0x10

	RegisterSm2execctrlFieldStatusnShift = 0
	RegisterSm2execctrlFieldStatusnMask  = 0x1f
)

// GetStatusn Comparison level or IRQ index for the MOV x, STATUS instruction. If STATUS_SEL is TXLEVEL or RXLEVEL, then values of STATUS_N greater than the current FIFO depth are reserved, and have undefined behaviour.
func (r *RegisterSm2execctrlType) GetStatusn() RegisterSm2execctrlFieldStatus_nEnumType {
	return RegisterSm2execctrlFieldStatus_nEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSm2execctrlFieldStatusnMask) >> RegisterSm2execctrlFieldStatusnShift)
}

// SetStatusn Comparison level or IRQ index for the MOV x, STATUS instruction. If STATUS_SEL is TXLEVEL or RXLEVEL, then values of STATUS_N greater than the current FIFO depth are reserved, and have undefined behaviour.
func (r *RegisterSm2execctrlType) SetStatusn(value RegisterSm2execctrlFieldStatus_nEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm2execctrlFieldStatusnMask)|(uint32(value)<<RegisterSm2execctrlFieldStatusnShift))
}

type RegisterSm2execctrlFieldStatus_selEnumType uint8

const (
	// RegisterSm2execctrlFieldStatusselEnumTxlevel All-ones if TX FIFO level < N, otherwise all-zeroes
	RegisterSm2execctrlFieldStatusselEnumTxlevel RegisterSm2execctrlFieldStatus_selEnumType = 0x0

	// RegisterSm2execctrlFieldStatusselEnumRxlevel All-ones if RX FIFO level < N, otherwise all-zeroes
	RegisterSm2execctrlFieldStatusselEnumRxlevel RegisterSm2execctrlFieldStatus_selEnumType = 0x1

	// RegisterSm2execctrlFieldStatusselEnumIrq All-ones if the indexed IRQ flag is raised, otherwise all-zeroes
	RegisterSm2execctrlFieldStatusselEnumIrq RegisterSm2execctrlFieldStatus_selEnumType = 0x2

	RegisterSm2execctrlFieldStatusselShift = 5
	RegisterSm2execctrlFieldStatusselMask  = 0x60
)

// GetStatussel Comparison used for the MOV x, STATUS instruction.
func (r *RegisterSm2execctrlType) GetStatussel() RegisterSm2execctrlFieldStatus_selEnumType {
	return RegisterSm2execctrlFieldStatus_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSm2execctrlFieldStatusselMask) >> RegisterSm2execctrlFieldStatusselShift)
}

// SetStatussel Comparison used for the MOV x, STATUS instruction.
func (r *RegisterSm2execctrlType) SetStatussel(value RegisterSm2execctrlFieldStatus_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm2execctrlFieldStatusselMask)|(uint32(value)<<RegisterSm2execctrlFieldStatusselShift))
}

const (
	RegisterSm2execctrlFieldWrapbottomShift = 7
	RegisterSm2execctrlFieldWrapbottomMask  = 0xf80
)

// GetWrapbottom After reaching wrap_top, execution is wrapped to this address.
func (r *RegisterSm2execctrlType) GetWrapbottom() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm2execctrlFieldWrapbottomMask) >> RegisterSm2execctrlFieldWrapbottomShift)
}

// SetWrapbottom After reaching wrap_top, execution is wrapped to this address.
func (r *RegisterSm2execctrlType) SetWrapbottom(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm2execctrlFieldWrapbottomMask)|(uint32(value)<<RegisterSm2execctrlFieldWrapbottomShift))
}

const (
	RegisterSm2execctrlFieldWraptopShift = 12
	RegisterSm2execctrlFieldWraptopMask  = 0x1f000
)

// GetWraptop After reaching this address, execution is wrapped to wrap_bottom. If the instruction is a jump, and the jump condition is true, the jump takes priority.
func (r *RegisterSm2execctrlType) GetWraptop() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm2execctrlFieldWraptopMask) >> RegisterSm2execctrlFieldWraptopShift)
}

// SetWraptop After reaching this address, execution is wrapped to wrap_bottom. If the instruction is a jump, and the jump condition is true, the jump takes priority.
func (r *RegisterSm2execctrlType) SetWraptop(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm2execctrlFieldWraptopMask)|(uint32(value)<<RegisterSm2execctrlFieldWraptopShift))
}

const (
	RegisterSm2execctrlFieldOutstickyShift = 17
	RegisterSm2execctrlFieldOutstickyMask  = 0x20000
)

// GetOutsticky Continuously assert the most recent OUT/SET to the pins
func (r *RegisterSm2execctrlType) GetOutsticky() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm2execctrlFieldOutstickyMask) != 0
}

// SetOutsticky Continuously assert the most recent OUT/SET to the pins
func (r *RegisterSm2execctrlType) SetOutsticky(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm2execctrlFieldOutstickyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm2execctrlFieldOutstickyMask)
	}
}

const (
	RegisterSm2execctrlFieldInlineoutenShift = 18
	RegisterSm2execctrlFieldInlineoutenMask  = 0x40000
)

// GetInlineouten If 1, use a bit of OUT data as an auxiliary write enable When used in conjunction with OUT_STICKY, writes with an enable of 0 will deassert the latest pin write. This can create useful masking/override behaviour due to the priority ordering of state machine pin writes (SM0 < SM1 < ...)
func (r *RegisterSm2execctrlType) GetInlineouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm2execctrlFieldInlineoutenMask) != 0
}

// SetInlineouten If 1, use a bit of OUT data as an auxiliary write enable When used in conjunction with OUT_STICKY, writes with an enable of 0 will deassert the latest pin write. This can create useful masking/override behaviour due to the priority ordering of state machine pin writes (SM0 < SM1 < ...)
func (r *RegisterSm2execctrlType) SetInlineouten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm2execctrlFieldInlineoutenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm2execctrlFieldInlineoutenMask)
	}
}

const (
	RegisterSm2execctrlFieldOutenselShift = 19
	RegisterSm2execctrlFieldOutenselMask  = 0xf80000
)

// GetOutensel Which data bit to use for inline OUT enable
func (r *RegisterSm2execctrlType) GetOutensel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm2execctrlFieldOutenselMask) >> RegisterSm2execctrlFieldOutenselShift)
}

// SetOutensel Which data bit to use for inline OUT enable
func (r *RegisterSm2execctrlType) SetOutensel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm2execctrlFieldOutenselMask)|(uint32(value)<<RegisterSm2execctrlFieldOutenselShift))
}

const (
	RegisterSm2execctrlFieldJmppinShift = 24
	RegisterSm2execctrlFieldJmppinMask  = 0x1f000000
)

// GetJmppin The GPIO number to use as condition for JMP PIN. Unaffected by input mapping.
func (r *RegisterSm2execctrlType) GetJmppin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm2execctrlFieldJmppinMask) >> RegisterSm2execctrlFieldJmppinShift)
}

// SetJmppin The GPIO number to use as condition for JMP PIN. Unaffected by input mapping.
func (r *RegisterSm2execctrlType) SetJmppin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm2execctrlFieldJmppinMask)|(uint32(value)<<RegisterSm2execctrlFieldJmppinShift))
}

const (
	RegisterSm2execctrlFieldSidepindirShift = 29
	RegisterSm2execctrlFieldSidepindirMask  = 0x20000000
)

// GetSidepindir If 1, side-set data is asserted to pin directions, instead of pin values
func (r *RegisterSm2execctrlType) GetSidepindir() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm2execctrlFieldSidepindirMask) != 0
}

// SetSidepindir If 1, side-set data is asserted to pin directions, instead of pin values
func (r *RegisterSm2execctrlType) SetSidepindir(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm2execctrlFieldSidepindirMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm2execctrlFieldSidepindirMask)
	}
}

const (
	RegisterSm2execctrlFieldSideenShift = 30
	RegisterSm2execctrlFieldSideenMask  = 0x40000000
)

// GetSideen If 1, the MSB of the Delay/Side-set instruction field is used as side-set enable, rather than a side-set data bit. This allows instructions to perform side-set optionally, rather than on every instruction, but the maximum possible side-set width is reduced from 5 to 4. Note that the value of PINCTRL_SIDESET_COUNT is inclusive of this enable bit.
func (r *RegisterSm2execctrlType) GetSideen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm2execctrlFieldSideenMask) != 0
}

// SetSideen If 1, the MSB of the Delay/Side-set instruction field is used as side-set enable, rather than a side-set data bit. This allows instructions to perform side-set optionally, rather than on every instruction, but the maximum possible side-set width is reduced from 5 to 4. Note that the value of PINCTRL_SIDESET_COUNT is inclusive of this enable bit.
func (r *RegisterSm2execctrlType) SetSideen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm2execctrlFieldSideenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm2execctrlFieldSideenMask)
	}
}

const (
	RegisterSm2execctrlFieldExecstalledShift = 31
	RegisterSm2execctrlFieldExecstalledMask  = 0x80000000
)

// GetExecstalled If 1, an instruction written to SMx_INSTR is stalled, and latched by the state machine. Will clear to 0 once this instruction completes.
func (r *RegisterSm2execctrlType) GetExecstalled() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm2execctrlFieldExecstalledMask) != 0
}

// RegisterSm2shiftctrlType Control behaviour of the input/output shift registers for state machine 2
type RegisterSm2shiftctrlType uint32

func (r *RegisterSm2shiftctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSm2shiftctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSm2shiftctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSm2shiftctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSm2shiftctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSm2shiftctrlFieldIncountShift = 0
	RegisterSm2shiftctrlFieldIncountMask  = 0x1f
)

// GetIncount Set the number of pins which are not masked to 0 when read by an IN PINS, WAIT PIN or MOV x, PINS instruction. For example, an IN_COUNT of 5 means that the 5 LSBs of the IN pin group are visible (bits 4:0), but the remaining 27 MSBs are masked to 0. A count of 32 is encoded with a field value of 0, so the default behaviour is to not perform any masking. Note this masking is applied in addition to the masking usually performed by the IN instruction. This is mainly useful for the MOV x, PINS instruction, which otherwise has no way of masking pins.
func (r *RegisterSm2shiftctrlType) GetIncount() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm2shiftctrlFieldIncountMask) >> RegisterSm2shiftctrlFieldIncountShift)
}

// SetIncount Set the number of pins which are not masked to 0 when read by an IN PINS, WAIT PIN or MOV x, PINS instruction. For example, an IN_COUNT of 5 means that the 5 LSBs of the IN pin group are visible (bits 4:0), but the remaining 27 MSBs are masked to 0. A count of 32 is encoded with a field value of 0, so the default behaviour is to not perform any masking. Note this masking is applied in addition to the masking usually performed by the IN instruction. This is mainly useful for the MOV x, PINS instruction, which otherwise has no way of masking pins.
func (r *RegisterSm2shiftctrlType) SetIncount(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm2shiftctrlFieldIncountMask)|(uint32(value)<<RegisterSm2shiftctrlFieldIncountShift))
}

const (
	RegisterSm2shiftctrlFieldFjoinrxgetShift = 14
	RegisterSm2shiftctrlFieldFjoinrxgetMask  = 0x4000
)

// GetFjoinrxget If 1, disable this state machine's RX FIFO, make its storage available for random read access by the state machine (using the `get` instruction) and, unless FJOIN_RX_PUT is also set, random write access by the processor (through the RXFx_PUTGETy registers). If FJOIN_RX_PUT and FJOIN_RX_GET are both set, then the RX FIFO's registers can be randomly read/written by the state machine, but are completely inaccessible to the processor. Setting this bit will clear the FJOIN_TX and FJOIN_RX bits.
func (r *RegisterSm2shiftctrlType) GetFjoinrxget() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm2shiftctrlFieldFjoinrxgetMask) != 0
}

// SetFjoinrxget If 1, disable this state machine's RX FIFO, make its storage available for random read access by the state machine (using the `get` instruction) and, unless FJOIN_RX_PUT is also set, random write access by the processor (through the RXFx_PUTGETy registers). If FJOIN_RX_PUT and FJOIN_RX_GET are both set, then the RX FIFO's registers can be randomly read/written by the state machine, but are completely inaccessible to the processor. Setting this bit will clear the FJOIN_TX and FJOIN_RX bits.
func (r *RegisterSm2shiftctrlType) SetFjoinrxget(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm2shiftctrlFieldFjoinrxgetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm2shiftctrlFieldFjoinrxgetMask)
	}
}

const (
	RegisterSm2shiftctrlFieldFjoinrxputShift = 15
	RegisterSm2shiftctrlFieldFjoinrxputMask  = 0x8000
)

// GetFjoinrxput If 1, disable this state machine's RX FIFO, make its storage available for random write access by the state machine (using the `put` instruction) and, unless FJOIN_RX_GET is also set, random read access by the processor (through the RXFx_PUTGETy registers). If FJOIN_RX_PUT and FJOIN_RX_GET are both set, then the RX FIFO's registers can be randomly read/written by the state machine, but are completely inaccessible to the processor. Setting this bit will clear the FJOIN_TX and FJOIN_RX bits.
func (r *RegisterSm2shiftctrlType) GetFjoinrxput() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm2shiftctrlFieldFjoinrxputMask) != 0
}

// SetFjoinrxput If 1, disable this state machine's RX FIFO, make its storage available for random write access by the state machine (using the `put` instruction) and, unless FJOIN_RX_GET is also set, random read access by the processor (through the RXFx_PUTGETy registers). If FJOIN_RX_PUT and FJOIN_RX_GET are both set, then the RX FIFO's registers can be randomly read/written by the state machine, but are completely inaccessible to the processor. Setting this bit will clear the FJOIN_TX and FJOIN_RX bits.
func (r *RegisterSm2shiftctrlType) SetFjoinrxput(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm2shiftctrlFieldFjoinrxputMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm2shiftctrlFieldFjoinrxputMask)
	}
}

const (
	RegisterSm2shiftctrlFieldAutopushShift = 16
	RegisterSm2shiftctrlFieldAutopushMask  = 0x10000
)

// GetAutopush Push automatically when the input shift register is filled, i.e. on an IN instruction which causes the input shift counter to reach or exceed PUSH_THRESH.
func (r *RegisterSm2shiftctrlType) GetAutopush() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm2shiftctrlFieldAutopushMask) != 0
}

// SetAutopush Push automatically when the input shift register is filled, i.e. on an IN instruction which causes the input shift counter to reach or exceed PUSH_THRESH.
func (r *RegisterSm2shiftctrlType) SetAutopush(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm2shiftctrlFieldAutopushMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm2shiftctrlFieldAutopushMask)
	}
}

const (
	RegisterSm2shiftctrlFieldAutopullShift = 17
	RegisterSm2shiftctrlFieldAutopullMask  = 0x20000
)

// GetAutopull Pull automatically when the output shift register is emptied, i.e. on or following an OUT instruction which causes the output shift counter to reach or exceed PULL_THRESH.
func (r *RegisterSm2shiftctrlType) GetAutopull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm2shiftctrlFieldAutopullMask) != 0
}

// SetAutopull Pull automatically when the output shift register is emptied, i.e. on or following an OUT instruction which causes the output shift counter to reach or exceed PULL_THRESH.
func (r *RegisterSm2shiftctrlType) SetAutopull(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm2shiftctrlFieldAutopullMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm2shiftctrlFieldAutopullMask)
	}
}

const (
	RegisterSm2shiftctrlFieldInshiftdirShift = 18
	RegisterSm2shiftctrlFieldInshiftdirMask  = 0x40000
)

// GetInshiftdir 1 = shift input shift register to right (data enters from left). 0 = to left.
func (r *RegisterSm2shiftctrlType) GetInshiftdir() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm2shiftctrlFieldInshiftdirMask) != 0
}

// SetInshiftdir 1 = shift input shift register to right (data enters from left). 0 = to left.
func (r *RegisterSm2shiftctrlType) SetInshiftdir(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm2shiftctrlFieldInshiftdirMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm2shiftctrlFieldInshiftdirMask)
	}
}

const (
	RegisterSm2shiftctrlFieldOutshiftdirShift = 19
	RegisterSm2shiftctrlFieldOutshiftdirMask  = 0x80000
)

// GetOutshiftdir 1 = shift out of output shift register to right. 0 = to left.
func (r *RegisterSm2shiftctrlType) GetOutshiftdir() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm2shiftctrlFieldOutshiftdirMask) != 0
}

// SetOutshiftdir 1 = shift out of output shift register to right. 0 = to left.
func (r *RegisterSm2shiftctrlType) SetOutshiftdir(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm2shiftctrlFieldOutshiftdirMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm2shiftctrlFieldOutshiftdirMask)
	}
}

const (
	RegisterSm2shiftctrlFieldPushthreshShift = 20
	RegisterSm2shiftctrlFieldPushthreshMask  = 0x1f00000
)

// GetPushthresh Number of bits shifted into ISR before autopush, or conditional push (PUSH IFFULL), will take place. Write 0 for value of 32.
func (r *RegisterSm2shiftctrlType) GetPushthresh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm2shiftctrlFieldPushthreshMask) >> RegisterSm2shiftctrlFieldPushthreshShift)
}

// SetPushthresh Number of bits shifted into ISR before autopush, or conditional push (PUSH IFFULL), will take place. Write 0 for value of 32.
func (r *RegisterSm2shiftctrlType) SetPushthresh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm2shiftctrlFieldPushthreshMask)|(uint32(value)<<RegisterSm2shiftctrlFieldPushthreshShift))
}

const (
	RegisterSm2shiftctrlFieldPullthreshShift = 25
	RegisterSm2shiftctrlFieldPullthreshMask  = 0x3e000000
)

// GetPullthresh Number of bits shifted out of OSR before autopull, or conditional pull (PULL IFEMPTY), will take place. Write 0 for value of 32.
func (r *RegisterSm2shiftctrlType) GetPullthresh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm2shiftctrlFieldPullthreshMask) >> RegisterSm2shiftctrlFieldPullthreshShift)
}

// SetPullthresh Number of bits shifted out of OSR before autopull, or conditional pull (PULL IFEMPTY), will take place. Write 0 for value of 32.
func (r *RegisterSm2shiftctrlType) SetPullthresh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm2shiftctrlFieldPullthreshMask)|(uint32(value)<<RegisterSm2shiftctrlFieldPullthreshShift))
}

const (
	RegisterSm2shiftctrlFieldFjointxShift = 30
	RegisterSm2shiftctrlFieldFjointxMask  = 0x40000000
)

// GetFjointx When 1, TX FIFO steals the RX FIFO's storage, and becomes twice as deep. RX FIFO is disabled as a result (always reads as both full and empty). FIFOs are flushed when this bit is changed.
func (r *RegisterSm2shiftctrlType) GetFjointx() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm2shiftctrlFieldFjointxMask) != 0
}

// SetFjointx When 1, TX FIFO steals the RX FIFO's storage, and becomes twice as deep. RX FIFO is disabled as a result (always reads as both full and empty). FIFOs are flushed when this bit is changed.
func (r *RegisterSm2shiftctrlType) SetFjointx(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm2shiftctrlFieldFjointxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm2shiftctrlFieldFjointxMask)
	}
}

const (
	RegisterSm2shiftctrlFieldFjoinrxShift = 31
	RegisterSm2shiftctrlFieldFjoinrxMask  = 0x80000000
)

// GetFjoinrx When 1, RX FIFO steals the TX FIFO's storage, and becomes twice as deep. TX FIFO is disabled as a result (always reads as both full and empty). FIFOs are flushed when this bit is changed.
func (r *RegisterSm2shiftctrlType) GetFjoinrx() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm2shiftctrlFieldFjoinrxMask) != 0
}

// SetFjoinrx When 1, RX FIFO steals the TX FIFO's storage, and becomes twice as deep. TX FIFO is disabled as a result (always reads as both full and empty). FIFOs are flushed when this bit is changed.
func (r *RegisterSm2shiftctrlType) SetFjoinrx(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm2shiftctrlFieldFjoinrxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm2shiftctrlFieldFjoinrxMask)
	}
}

// RegisterSm2addrType Current instruction address of state machine 2
type RegisterSm2addrType uint32

func (r *RegisterSm2addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSm2addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSm2addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSm2addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSm2addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSm2addrFieldSm2addrShift = 0
	RegisterSm2addrFieldSm2addrMask  = 0x1f
)

func (r *RegisterSm2addrType) GetSm2addr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm2addrFieldSm2addrMask) >> RegisterSm2addrFieldSm2addrShift)
}

// RegisterSm2instrType Read to see the instruction currently addressed by state machine 2's program counter Write to execute an instruction immediately (including jumps) and then resume execution.
type RegisterSm2instrType uint32

func (r *RegisterSm2instrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSm2instrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSm2instrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSm2instrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSm2instrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSm2instrFieldSm2instrShift = 0
	RegisterSm2instrFieldSm2instrMask  = 0xffff
)

func (r *RegisterSm2instrType) GetSm2instr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSm2instrFieldSm2instrMask) >> RegisterSm2instrFieldSm2instrShift)
}

func (r *RegisterSm2instrType) SetSm2instr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm2instrFieldSm2instrMask)|(uint32(value)<<RegisterSm2instrFieldSm2instrShift))
}

// RegisterSm2pinctrlType State machine pin control
type RegisterSm2pinctrlType uint32

func (r *RegisterSm2pinctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSm2pinctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSm2pinctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSm2pinctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSm2pinctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSm2pinctrlFieldOutbaseShift = 0
	RegisterSm2pinctrlFieldOutbaseMask  = 0x1f
)

// GetOutbase The lowest-numbered pin that will be affected by an OUT PINS, OUT PINDIRS or MOV PINS instruction. The data written to this pin will always be the least-significant bit of the OUT or MOV data.
func (r *RegisterSm2pinctrlType) GetOutbase() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm2pinctrlFieldOutbaseMask) >> RegisterSm2pinctrlFieldOutbaseShift)
}

// SetOutbase The lowest-numbered pin that will be affected by an OUT PINS, OUT PINDIRS or MOV PINS instruction. The data written to this pin will always be the least-significant bit of the OUT or MOV data.
func (r *RegisterSm2pinctrlType) SetOutbase(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm2pinctrlFieldOutbaseMask)|(uint32(value)<<RegisterSm2pinctrlFieldOutbaseShift))
}

const (
	RegisterSm2pinctrlFieldSetbaseShift = 5
	RegisterSm2pinctrlFieldSetbaseMask  = 0x3e0
)

// GetSetbase The lowest-numbered pin that will be affected by a SET PINS or SET PINDIRS instruction. The data written to this pin is the least-significant bit of the SET data.
func (r *RegisterSm2pinctrlType) GetSetbase() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm2pinctrlFieldSetbaseMask) >> RegisterSm2pinctrlFieldSetbaseShift)
}

// SetSetbase The lowest-numbered pin that will be affected by a SET PINS or SET PINDIRS instruction. The data written to this pin is the least-significant bit of the SET data.
func (r *RegisterSm2pinctrlType) SetSetbase(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm2pinctrlFieldSetbaseMask)|(uint32(value)<<RegisterSm2pinctrlFieldSetbaseShift))
}

const (
	RegisterSm2pinctrlFieldSidesetbaseShift = 10
	RegisterSm2pinctrlFieldSidesetbaseMask  = 0x7c00
)

// GetSidesetbase The lowest-numbered pin that will be affected by a side-set operation. The MSBs of an instruction's side-set/delay field (up to 5, determined by SIDESET_COUNT) are used for side-set data, with the remaining LSBs used for delay. The least-significant bit of the side-set portion is the bit written to this pin, with more-significant bits written to higher-numbered pins.
func (r *RegisterSm2pinctrlType) GetSidesetbase() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm2pinctrlFieldSidesetbaseMask) >> RegisterSm2pinctrlFieldSidesetbaseShift)
}

// SetSidesetbase The lowest-numbered pin that will be affected by a side-set operation. The MSBs of an instruction's side-set/delay field (up to 5, determined by SIDESET_COUNT) are used for side-set data, with the remaining LSBs used for delay. The least-significant bit of the side-set portion is the bit written to this pin, with more-significant bits written to higher-numbered pins.
func (r *RegisterSm2pinctrlType) SetSidesetbase(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm2pinctrlFieldSidesetbaseMask)|(uint32(value)<<RegisterSm2pinctrlFieldSidesetbaseShift))
}

const (
	RegisterSm2pinctrlFieldInbaseShift = 15
	RegisterSm2pinctrlFieldInbaseMask  = 0xf8000
)

// GetInbase The pin which is mapped to the least-significant bit of a state machine's IN data bus. Higher-numbered pins are mapped to consecutively more-significant data bits, with a modulo of 32 applied to pin number.
func (r *RegisterSm2pinctrlType) GetInbase() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm2pinctrlFieldInbaseMask) >> RegisterSm2pinctrlFieldInbaseShift)
}

// SetInbase The pin which is mapped to the least-significant bit of a state machine's IN data bus. Higher-numbered pins are mapped to consecutively more-significant data bits, with a modulo of 32 applied to pin number.
func (r *RegisterSm2pinctrlType) SetInbase(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm2pinctrlFieldInbaseMask)|(uint32(value)<<RegisterSm2pinctrlFieldInbaseShift))
}

const (
	RegisterSm2pinctrlFieldOutcountShift = 20
	RegisterSm2pinctrlFieldOutcountMask  = 0x3f00000
)

// GetOutcount The number of pins asserted by an OUT PINS, OUT PINDIRS or MOV PINS instruction. In the range 0 to 32 inclusive.
func (r *RegisterSm2pinctrlType) GetOutcount() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm2pinctrlFieldOutcountMask) >> RegisterSm2pinctrlFieldOutcountShift)
}

// SetOutcount The number of pins asserted by an OUT PINS, OUT PINDIRS or MOV PINS instruction. In the range 0 to 32 inclusive.
func (r *RegisterSm2pinctrlType) SetOutcount(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm2pinctrlFieldOutcountMask)|(uint32(value)<<RegisterSm2pinctrlFieldOutcountShift))
}

const (
	RegisterSm2pinctrlFieldSetcountShift = 26
	RegisterSm2pinctrlFieldSetcountMask  = 0x1c000000
)

// GetSetcount The number of pins asserted by a SET. In the range 0 to 5 inclusive.
func (r *RegisterSm2pinctrlType) GetSetcount() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm2pinctrlFieldSetcountMask) >> RegisterSm2pinctrlFieldSetcountShift)
}

// SetSetcount The number of pins asserted by a SET. In the range 0 to 5 inclusive.
func (r *RegisterSm2pinctrlType) SetSetcount(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm2pinctrlFieldSetcountMask)|(uint32(value)<<RegisterSm2pinctrlFieldSetcountShift))
}

const (
	RegisterSm2pinctrlFieldSidesetcountShift = 29
	RegisterSm2pinctrlFieldSidesetcountMask  = 0xe0000000
)

// GetSidesetcount The number of MSBs of the Delay/Side-set instruction field which are used for side-set. Inclusive of the enable bit, if present. Minimum of 0 (all delay bits, no side-set) and maximum of 5 (all side-set, no delay).
func (r *RegisterSm2pinctrlType) GetSidesetcount() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm2pinctrlFieldSidesetcountMask) >> RegisterSm2pinctrlFieldSidesetcountShift)
}

// SetSidesetcount The number of MSBs of the Delay/Side-set instruction field which are used for side-set. Inclusive of the enable bit, if present. Minimum of 0 (all delay bits, no side-set) and maximum of 5 (all side-set, no delay).
func (r *RegisterSm2pinctrlType) SetSidesetcount(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm2pinctrlFieldSidesetcountMask)|(uint32(value)<<RegisterSm2pinctrlFieldSidesetcountShift))
}

// RegisterSm3clkdivType Clock divisor register for state machine 3 Frequency = clock freq / (CLKDIV_INT + CLKDIV_FRAC / 256)
type RegisterSm3clkdivType uint32

func (r *RegisterSm3clkdivType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSm3clkdivType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSm3clkdivType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSm3clkdivType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSm3clkdivType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSm3clkdivFieldFracShift = 8
	RegisterSm3clkdivFieldFracMask  = 0xff00
)

// GetFrac Fractional part of clock divisor
func (r *RegisterSm3clkdivType) GetFrac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm3clkdivFieldFracMask) >> RegisterSm3clkdivFieldFracShift)
}

// SetFrac Fractional part of clock divisor
func (r *RegisterSm3clkdivType) SetFrac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm3clkdivFieldFracMask)|(uint32(value)<<RegisterSm3clkdivFieldFracShift))
}

const (
	RegisterSm3clkdivFieldIntShift = 16
	RegisterSm3clkdivFieldIntMask  = 0xffff0000
)

// GetInt Effective frequency is sysclk/(int + frac/256). Value of 0 is interpreted as 65536. If INT is 0, FRAC must also be 0.
func (r *RegisterSm3clkdivType) GetInt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSm3clkdivFieldIntMask) >> RegisterSm3clkdivFieldIntShift)
}

// SetInt Effective frequency is sysclk/(int + frac/256). Value of 0 is interpreted as 65536. If INT is 0, FRAC must also be 0.
func (r *RegisterSm3clkdivType) SetInt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm3clkdivFieldIntMask)|(uint32(value)<<RegisterSm3clkdivFieldIntShift))
}

// RegisterSm3execctrlType Execution/behavioural settings for state machine 3
type RegisterSm3execctrlType uint32

func (r *RegisterSm3execctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSm3execctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSm3execctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSm3execctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSm3execctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSm3execctrlFieldStatus_nEnumType uint8

const (
	// RegisterSm3execctrlFieldStatusnEnumIrq Index 0-7 of an IRQ flag in this PIO block
	RegisterSm3execctrlFieldStatusnEnumIrq RegisterSm3execctrlFieldStatus_nEnumType = 0x0

	// RegisterSm3execctrlFieldStatusnEnumIrq_prevpio Index 0-7 of an IRQ flag in the next lower-numbered PIO block
	RegisterSm3execctrlFieldStatusnEnumIrq_prevpio RegisterSm3execctrlFieldStatus_nEnumType = 0x8

	// RegisterSm3execctrlFieldStatusnEnumIrq_nextpio Index 0-7 of an IRQ flag in the next higher-numbered PIO block
	RegisterSm3execctrlFieldStatusnEnumIrq_nextpio RegisterSm3execctrlFieldStatus_nEnumType = 0x10

	RegisterSm3execctrlFieldStatusnShift = 0
	RegisterSm3execctrlFieldStatusnMask  = 0x1f
)

// GetStatusn Comparison level or IRQ index for the MOV x, STATUS instruction. If STATUS_SEL is TXLEVEL or RXLEVEL, then values of STATUS_N greater than the current FIFO depth are reserved, and have undefined behaviour.
func (r *RegisterSm3execctrlType) GetStatusn() RegisterSm3execctrlFieldStatus_nEnumType {
	return RegisterSm3execctrlFieldStatus_nEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSm3execctrlFieldStatusnMask) >> RegisterSm3execctrlFieldStatusnShift)
}

// SetStatusn Comparison level or IRQ index for the MOV x, STATUS instruction. If STATUS_SEL is TXLEVEL or RXLEVEL, then values of STATUS_N greater than the current FIFO depth are reserved, and have undefined behaviour.
func (r *RegisterSm3execctrlType) SetStatusn(value RegisterSm3execctrlFieldStatus_nEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm3execctrlFieldStatusnMask)|(uint32(value)<<RegisterSm3execctrlFieldStatusnShift))
}

type RegisterSm3execctrlFieldStatus_selEnumType uint8

const (
	// RegisterSm3execctrlFieldStatusselEnumTxlevel All-ones if TX FIFO level < N, otherwise all-zeroes
	RegisterSm3execctrlFieldStatusselEnumTxlevel RegisterSm3execctrlFieldStatus_selEnumType = 0x0

	// RegisterSm3execctrlFieldStatusselEnumRxlevel All-ones if RX FIFO level < N, otherwise all-zeroes
	RegisterSm3execctrlFieldStatusselEnumRxlevel RegisterSm3execctrlFieldStatus_selEnumType = 0x1

	// RegisterSm3execctrlFieldStatusselEnumIrq All-ones if the indexed IRQ flag is raised, otherwise all-zeroes
	RegisterSm3execctrlFieldStatusselEnumIrq RegisterSm3execctrlFieldStatus_selEnumType = 0x2

	RegisterSm3execctrlFieldStatusselShift = 5
	RegisterSm3execctrlFieldStatusselMask  = 0x60
)

// GetStatussel Comparison used for the MOV x, STATUS instruction.
func (r *RegisterSm3execctrlType) GetStatussel() RegisterSm3execctrlFieldStatus_selEnumType {
	return RegisterSm3execctrlFieldStatus_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSm3execctrlFieldStatusselMask) >> RegisterSm3execctrlFieldStatusselShift)
}

// SetStatussel Comparison used for the MOV x, STATUS instruction.
func (r *RegisterSm3execctrlType) SetStatussel(value RegisterSm3execctrlFieldStatus_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm3execctrlFieldStatusselMask)|(uint32(value)<<RegisterSm3execctrlFieldStatusselShift))
}

const (
	RegisterSm3execctrlFieldWrapbottomShift = 7
	RegisterSm3execctrlFieldWrapbottomMask  = 0xf80
)

// GetWrapbottom After reaching wrap_top, execution is wrapped to this address.
func (r *RegisterSm3execctrlType) GetWrapbottom() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm3execctrlFieldWrapbottomMask) >> RegisterSm3execctrlFieldWrapbottomShift)
}

// SetWrapbottom After reaching wrap_top, execution is wrapped to this address.
func (r *RegisterSm3execctrlType) SetWrapbottom(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm3execctrlFieldWrapbottomMask)|(uint32(value)<<RegisterSm3execctrlFieldWrapbottomShift))
}

const (
	RegisterSm3execctrlFieldWraptopShift = 12
	RegisterSm3execctrlFieldWraptopMask  = 0x1f000
)

// GetWraptop After reaching this address, execution is wrapped to wrap_bottom. If the instruction is a jump, and the jump condition is true, the jump takes priority.
func (r *RegisterSm3execctrlType) GetWraptop() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm3execctrlFieldWraptopMask) >> RegisterSm3execctrlFieldWraptopShift)
}

// SetWraptop After reaching this address, execution is wrapped to wrap_bottom. If the instruction is a jump, and the jump condition is true, the jump takes priority.
func (r *RegisterSm3execctrlType) SetWraptop(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm3execctrlFieldWraptopMask)|(uint32(value)<<RegisterSm3execctrlFieldWraptopShift))
}

const (
	RegisterSm3execctrlFieldOutstickyShift = 17
	RegisterSm3execctrlFieldOutstickyMask  = 0x20000
)

// GetOutsticky Continuously assert the most recent OUT/SET to the pins
func (r *RegisterSm3execctrlType) GetOutsticky() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm3execctrlFieldOutstickyMask) != 0
}

// SetOutsticky Continuously assert the most recent OUT/SET to the pins
func (r *RegisterSm3execctrlType) SetOutsticky(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm3execctrlFieldOutstickyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm3execctrlFieldOutstickyMask)
	}
}

const (
	RegisterSm3execctrlFieldInlineoutenShift = 18
	RegisterSm3execctrlFieldInlineoutenMask  = 0x40000
)

// GetInlineouten If 1, use a bit of OUT data as an auxiliary write enable When used in conjunction with OUT_STICKY, writes with an enable of 0 will deassert the latest pin write. This can create useful masking/override behaviour due to the priority ordering of state machine pin writes (SM0 < SM1 < ...)
func (r *RegisterSm3execctrlType) GetInlineouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm3execctrlFieldInlineoutenMask) != 0
}

// SetInlineouten If 1, use a bit of OUT data as an auxiliary write enable When used in conjunction with OUT_STICKY, writes with an enable of 0 will deassert the latest pin write. This can create useful masking/override behaviour due to the priority ordering of state machine pin writes (SM0 < SM1 < ...)
func (r *RegisterSm3execctrlType) SetInlineouten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm3execctrlFieldInlineoutenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm3execctrlFieldInlineoutenMask)
	}
}

const (
	RegisterSm3execctrlFieldOutenselShift = 19
	RegisterSm3execctrlFieldOutenselMask  = 0xf80000
)

// GetOutensel Which data bit to use for inline OUT enable
func (r *RegisterSm3execctrlType) GetOutensel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm3execctrlFieldOutenselMask) >> RegisterSm3execctrlFieldOutenselShift)
}

// SetOutensel Which data bit to use for inline OUT enable
func (r *RegisterSm3execctrlType) SetOutensel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm3execctrlFieldOutenselMask)|(uint32(value)<<RegisterSm3execctrlFieldOutenselShift))
}

const (
	RegisterSm3execctrlFieldJmppinShift = 24
	RegisterSm3execctrlFieldJmppinMask  = 0x1f000000
)

// GetJmppin The GPIO number to use as condition for JMP PIN. Unaffected by input mapping.
func (r *RegisterSm3execctrlType) GetJmppin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm3execctrlFieldJmppinMask) >> RegisterSm3execctrlFieldJmppinShift)
}

// SetJmppin The GPIO number to use as condition for JMP PIN. Unaffected by input mapping.
func (r *RegisterSm3execctrlType) SetJmppin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm3execctrlFieldJmppinMask)|(uint32(value)<<RegisterSm3execctrlFieldJmppinShift))
}

const (
	RegisterSm3execctrlFieldSidepindirShift = 29
	RegisterSm3execctrlFieldSidepindirMask  = 0x20000000
)

// GetSidepindir If 1, side-set data is asserted to pin directions, instead of pin values
func (r *RegisterSm3execctrlType) GetSidepindir() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm3execctrlFieldSidepindirMask) != 0
}

// SetSidepindir If 1, side-set data is asserted to pin directions, instead of pin values
func (r *RegisterSm3execctrlType) SetSidepindir(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm3execctrlFieldSidepindirMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm3execctrlFieldSidepindirMask)
	}
}

const (
	RegisterSm3execctrlFieldSideenShift = 30
	RegisterSm3execctrlFieldSideenMask  = 0x40000000
)

// GetSideen If 1, the MSB of the Delay/Side-set instruction field is used as side-set enable, rather than a side-set data bit. This allows instructions to perform side-set optionally, rather than on every instruction, but the maximum possible side-set width is reduced from 5 to 4. Note that the value of PINCTRL_SIDESET_COUNT is inclusive of this enable bit.
func (r *RegisterSm3execctrlType) GetSideen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm3execctrlFieldSideenMask) != 0
}

// SetSideen If 1, the MSB of the Delay/Side-set instruction field is used as side-set enable, rather than a side-set data bit. This allows instructions to perform side-set optionally, rather than on every instruction, but the maximum possible side-set width is reduced from 5 to 4. Note that the value of PINCTRL_SIDESET_COUNT is inclusive of this enable bit.
func (r *RegisterSm3execctrlType) SetSideen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm3execctrlFieldSideenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm3execctrlFieldSideenMask)
	}
}

const (
	RegisterSm3execctrlFieldExecstalledShift = 31
	RegisterSm3execctrlFieldExecstalledMask  = 0x80000000
)

// GetExecstalled If 1, an instruction written to SMx_INSTR is stalled, and latched by the state machine. Will clear to 0 once this instruction completes.
func (r *RegisterSm3execctrlType) GetExecstalled() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm3execctrlFieldExecstalledMask) != 0
}

// RegisterSm3shiftctrlType Control behaviour of the input/output shift registers for state machine 3
type RegisterSm3shiftctrlType uint32

func (r *RegisterSm3shiftctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSm3shiftctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSm3shiftctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSm3shiftctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSm3shiftctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSm3shiftctrlFieldIncountShift = 0
	RegisterSm3shiftctrlFieldIncountMask  = 0x1f
)

// GetIncount Set the number of pins which are not masked to 0 when read by an IN PINS, WAIT PIN or MOV x, PINS instruction. For example, an IN_COUNT of 5 means that the 5 LSBs of the IN pin group are visible (bits 4:0), but the remaining 27 MSBs are masked to 0. A count of 32 is encoded with a field value of 0, so the default behaviour is to not perform any masking. Note this masking is applied in addition to the masking usually performed by the IN instruction. This is mainly useful for the MOV x, PINS instruction, which otherwise has no way of masking pins.
func (r *RegisterSm3shiftctrlType) GetIncount() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm3shiftctrlFieldIncountMask) >> RegisterSm3shiftctrlFieldIncountShift)
}

// SetIncount Set the number of pins which are not masked to 0 when read by an IN PINS, WAIT PIN or MOV x, PINS instruction. For example, an IN_COUNT of 5 means that the 5 LSBs of the IN pin group are visible (bits 4:0), but the remaining 27 MSBs are masked to 0. A count of 32 is encoded with a field value of 0, so the default behaviour is to not perform any masking. Note this masking is applied in addition to the masking usually performed by the IN instruction. This is mainly useful for the MOV x, PINS instruction, which otherwise has no way of masking pins.
func (r *RegisterSm3shiftctrlType) SetIncount(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm3shiftctrlFieldIncountMask)|(uint32(value)<<RegisterSm3shiftctrlFieldIncountShift))
}

const (
	RegisterSm3shiftctrlFieldFjoinrxgetShift = 14
	RegisterSm3shiftctrlFieldFjoinrxgetMask  = 0x4000
)

// GetFjoinrxget If 1, disable this state machine's RX FIFO, make its storage available for random read access by the state machine (using the `get` instruction) and, unless FJOIN_RX_PUT is also set, random write access by the processor (through the RXFx_PUTGETy registers). If FJOIN_RX_PUT and FJOIN_RX_GET are both set, then the RX FIFO's registers can be randomly read/written by the state machine, but are completely inaccessible to the processor. Setting this bit will clear the FJOIN_TX and FJOIN_RX bits.
func (r *RegisterSm3shiftctrlType) GetFjoinrxget() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm3shiftctrlFieldFjoinrxgetMask) != 0
}

// SetFjoinrxget If 1, disable this state machine's RX FIFO, make its storage available for random read access by the state machine (using the `get` instruction) and, unless FJOIN_RX_PUT is also set, random write access by the processor (through the RXFx_PUTGETy registers). If FJOIN_RX_PUT and FJOIN_RX_GET are both set, then the RX FIFO's registers can be randomly read/written by the state machine, but are completely inaccessible to the processor. Setting this bit will clear the FJOIN_TX and FJOIN_RX bits.
func (r *RegisterSm3shiftctrlType) SetFjoinrxget(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm3shiftctrlFieldFjoinrxgetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm3shiftctrlFieldFjoinrxgetMask)
	}
}

const (
	RegisterSm3shiftctrlFieldFjoinrxputShift = 15
	RegisterSm3shiftctrlFieldFjoinrxputMask  = 0x8000
)

// GetFjoinrxput If 1, disable this state machine's RX FIFO, make its storage available for random write access by the state machine (using the `put` instruction) and, unless FJOIN_RX_GET is also set, random read access by the processor (through the RXFx_PUTGETy registers). If FJOIN_RX_PUT and FJOIN_RX_GET are both set, then the RX FIFO's registers can be randomly read/written by the state machine, but are completely inaccessible to the processor. Setting this bit will clear the FJOIN_TX and FJOIN_RX bits.
func (r *RegisterSm3shiftctrlType) GetFjoinrxput() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm3shiftctrlFieldFjoinrxputMask) != 0
}

// SetFjoinrxput If 1, disable this state machine's RX FIFO, make its storage available for random write access by the state machine (using the `put` instruction) and, unless FJOIN_RX_GET is also set, random read access by the processor (through the RXFx_PUTGETy registers). If FJOIN_RX_PUT and FJOIN_RX_GET are both set, then the RX FIFO's registers can be randomly read/written by the state machine, but are completely inaccessible to the processor. Setting this bit will clear the FJOIN_TX and FJOIN_RX bits.
func (r *RegisterSm3shiftctrlType) SetFjoinrxput(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm3shiftctrlFieldFjoinrxputMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm3shiftctrlFieldFjoinrxputMask)
	}
}

const (
	RegisterSm3shiftctrlFieldAutopushShift = 16
	RegisterSm3shiftctrlFieldAutopushMask  = 0x10000
)

// GetAutopush Push automatically when the input shift register is filled, i.e. on an IN instruction which causes the input shift counter to reach or exceed PUSH_THRESH.
func (r *RegisterSm3shiftctrlType) GetAutopush() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm3shiftctrlFieldAutopushMask) != 0
}

// SetAutopush Push automatically when the input shift register is filled, i.e. on an IN instruction which causes the input shift counter to reach or exceed PUSH_THRESH.
func (r *RegisterSm3shiftctrlType) SetAutopush(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm3shiftctrlFieldAutopushMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm3shiftctrlFieldAutopushMask)
	}
}

const (
	RegisterSm3shiftctrlFieldAutopullShift = 17
	RegisterSm3shiftctrlFieldAutopullMask  = 0x20000
)

// GetAutopull Pull automatically when the output shift register is emptied, i.e. on or following an OUT instruction which causes the output shift counter to reach or exceed PULL_THRESH.
func (r *RegisterSm3shiftctrlType) GetAutopull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm3shiftctrlFieldAutopullMask) != 0
}

// SetAutopull Pull automatically when the output shift register is emptied, i.e. on or following an OUT instruction which causes the output shift counter to reach or exceed PULL_THRESH.
func (r *RegisterSm3shiftctrlType) SetAutopull(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm3shiftctrlFieldAutopullMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm3shiftctrlFieldAutopullMask)
	}
}

const (
	RegisterSm3shiftctrlFieldInshiftdirShift = 18
	RegisterSm3shiftctrlFieldInshiftdirMask  = 0x40000
)

// GetInshiftdir 1 = shift input shift register to right (data enters from left). 0 = to left.
func (r *RegisterSm3shiftctrlType) GetInshiftdir() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm3shiftctrlFieldInshiftdirMask) != 0
}

// SetInshiftdir 1 = shift input shift register to right (data enters from left). 0 = to left.
func (r *RegisterSm3shiftctrlType) SetInshiftdir(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm3shiftctrlFieldInshiftdirMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm3shiftctrlFieldInshiftdirMask)
	}
}

const (
	RegisterSm3shiftctrlFieldOutshiftdirShift = 19
	RegisterSm3shiftctrlFieldOutshiftdirMask  = 0x80000
)

// GetOutshiftdir 1 = shift out of output shift register to right. 0 = to left.
func (r *RegisterSm3shiftctrlType) GetOutshiftdir() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm3shiftctrlFieldOutshiftdirMask) != 0
}

// SetOutshiftdir 1 = shift out of output shift register to right. 0 = to left.
func (r *RegisterSm3shiftctrlType) SetOutshiftdir(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm3shiftctrlFieldOutshiftdirMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm3shiftctrlFieldOutshiftdirMask)
	}
}

const (
	RegisterSm3shiftctrlFieldPushthreshShift = 20
	RegisterSm3shiftctrlFieldPushthreshMask  = 0x1f00000
)

// GetPushthresh Number of bits shifted into ISR before autopush, or conditional push (PUSH IFFULL), will take place. Write 0 for value of 32.
func (r *RegisterSm3shiftctrlType) GetPushthresh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm3shiftctrlFieldPushthreshMask) >> RegisterSm3shiftctrlFieldPushthreshShift)
}

// SetPushthresh Number of bits shifted into ISR before autopush, or conditional push (PUSH IFFULL), will take place. Write 0 for value of 32.
func (r *RegisterSm3shiftctrlType) SetPushthresh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm3shiftctrlFieldPushthreshMask)|(uint32(value)<<RegisterSm3shiftctrlFieldPushthreshShift))
}

const (
	RegisterSm3shiftctrlFieldPullthreshShift = 25
	RegisterSm3shiftctrlFieldPullthreshMask  = 0x3e000000
)

// GetPullthresh Number of bits shifted out of OSR before autopull, or conditional pull (PULL IFEMPTY), will take place. Write 0 for value of 32.
func (r *RegisterSm3shiftctrlType) GetPullthresh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm3shiftctrlFieldPullthreshMask) >> RegisterSm3shiftctrlFieldPullthreshShift)
}

// SetPullthresh Number of bits shifted out of OSR before autopull, or conditional pull (PULL IFEMPTY), will take place. Write 0 for value of 32.
func (r *RegisterSm3shiftctrlType) SetPullthresh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm3shiftctrlFieldPullthreshMask)|(uint32(value)<<RegisterSm3shiftctrlFieldPullthreshShift))
}

const (
	RegisterSm3shiftctrlFieldFjointxShift = 30
	RegisterSm3shiftctrlFieldFjointxMask  = 0x40000000
)

// GetFjointx When 1, TX FIFO steals the RX FIFO's storage, and becomes twice as deep. RX FIFO is disabled as a result (always reads as both full and empty). FIFOs are flushed when this bit is changed.
func (r *RegisterSm3shiftctrlType) GetFjointx() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm3shiftctrlFieldFjointxMask) != 0
}

// SetFjointx When 1, TX FIFO steals the RX FIFO's storage, and becomes twice as deep. RX FIFO is disabled as a result (always reads as both full and empty). FIFOs are flushed when this bit is changed.
func (r *RegisterSm3shiftctrlType) SetFjointx(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm3shiftctrlFieldFjointxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm3shiftctrlFieldFjointxMask)
	}
}

const (
	RegisterSm3shiftctrlFieldFjoinrxShift = 31
	RegisterSm3shiftctrlFieldFjoinrxMask  = 0x80000000
)

// GetFjoinrx When 1, RX FIFO steals the TX FIFO's storage, and becomes twice as deep. TX FIFO is disabled as a result (always reads as both full and empty). FIFOs are flushed when this bit is changed.
func (r *RegisterSm3shiftctrlType) GetFjoinrx() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSm3shiftctrlFieldFjoinrxMask) != 0
}

// SetFjoinrx When 1, RX FIFO steals the TX FIFO's storage, and becomes twice as deep. TX FIFO is disabled as a result (always reads as both full and empty). FIFOs are flushed when this bit is changed.
func (r *RegisterSm3shiftctrlType) SetFjoinrx(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSm3shiftctrlFieldFjoinrxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSm3shiftctrlFieldFjoinrxMask)
	}
}

// RegisterSm3addrType Current instruction address of state machine 3
type RegisterSm3addrType uint32

func (r *RegisterSm3addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSm3addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSm3addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSm3addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSm3addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSm3addrFieldSm3addrShift = 0
	RegisterSm3addrFieldSm3addrMask  = 0x1f
)

func (r *RegisterSm3addrType) GetSm3addr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm3addrFieldSm3addrMask) >> RegisterSm3addrFieldSm3addrShift)
}

// RegisterSm3instrType Read to see the instruction currently addressed by state machine 3's program counter Write to execute an instruction immediately (including jumps) and then resume execution.
type RegisterSm3instrType uint32

func (r *RegisterSm3instrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSm3instrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSm3instrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSm3instrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSm3instrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSm3instrFieldSm3instrShift = 0
	RegisterSm3instrFieldSm3instrMask  = 0xffff
)

func (r *RegisterSm3instrType) GetSm3instr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSm3instrFieldSm3instrMask) >> RegisterSm3instrFieldSm3instrShift)
}

func (r *RegisterSm3instrType) SetSm3instr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm3instrFieldSm3instrMask)|(uint32(value)<<RegisterSm3instrFieldSm3instrShift))
}

// RegisterSm3pinctrlType State machine pin control
type RegisterSm3pinctrlType uint32

func (r *RegisterSm3pinctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSm3pinctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSm3pinctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSm3pinctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSm3pinctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSm3pinctrlFieldOutbaseShift = 0
	RegisterSm3pinctrlFieldOutbaseMask  = 0x1f
)

// GetOutbase The lowest-numbered pin that will be affected by an OUT PINS, OUT PINDIRS or MOV PINS instruction. The data written to this pin will always be the least-significant bit of the OUT or MOV data.
func (r *RegisterSm3pinctrlType) GetOutbase() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm3pinctrlFieldOutbaseMask) >> RegisterSm3pinctrlFieldOutbaseShift)
}

// SetOutbase The lowest-numbered pin that will be affected by an OUT PINS, OUT PINDIRS or MOV PINS instruction. The data written to this pin will always be the least-significant bit of the OUT or MOV data.
func (r *RegisterSm3pinctrlType) SetOutbase(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm3pinctrlFieldOutbaseMask)|(uint32(value)<<RegisterSm3pinctrlFieldOutbaseShift))
}

const (
	RegisterSm3pinctrlFieldSetbaseShift = 5
	RegisterSm3pinctrlFieldSetbaseMask  = 0x3e0
)

// GetSetbase The lowest-numbered pin that will be affected by a SET PINS or SET PINDIRS instruction. The data written to this pin is the least-significant bit of the SET data.
func (r *RegisterSm3pinctrlType) GetSetbase() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm3pinctrlFieldSetbaseMask) >> RegisterSm3pinctrlFieldSetbaseShift)
}

// SetSetbase The lowest-numbered pin that will be affected by a SET PINS or SET PINDIRS instruction. The data written to this pin is the least-significant bit of the SET data.
func (r *RegisterSm3pinctrlType) SetSetbase(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm3pinctrlFieldSetbaseMask)|(uint32(value)<<RegisterSm3pinctrlFieldSetbaseShift))
}

const (
	RegisterSm3pinctrlFieldSidesetbaseShift = 10
	RegisterSm3pinctrlFieldSidesetbaseMask  = 0x7c00
)

// GetSidesetbase The lowest-numbered pin that will be affected by a side-set operation. The MSBs of an instruction's side-set/delay field (up to 5, determined by SIDESET_COUNT) are used for side-set data, with the remaining LSBs used for delay. The least-significant bit of the side-set portion is the bit written to this pin, with more-significant bits written to higher-numbered pins.
func (r *RegisterSm3pinctrlType) GetSidesetbase() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm3pinctrlFieldSidesetbaseMask) >> RegisterSm3pinctrlFieldSidesetbaseShift)
}

// SetSidesetbase The lowest-numbered pin that will be affected by a side-set operation. The MSBs of an instruction's side-set/delay field (up to 5, determined by SIDESET_COUNT) are used for side-set data, with the remaining LSBs used for delay. The least-significant bit of the side-set portion is the bit written to this pin, with more-significant bits written to higher-numbered pins.
func (r *RegisterSm3pinctrlType) SetSidesetbase(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm3pinctrlFieldSidesetbaseMask)|(uint32(value)<<RegisterSm3pinctrlFieldSidesetbaseShift))
}

const (
	RegisterSm3pinctrlFieldInbaseShift = 15
	RegisterSm3pinctrlFieldInbaseMask  = 0xf8000
)

// GetInbase The pin which is mapped to the least-significant bit of a state machine's IN data bus. Higher-numbered pins are mapped to consecutively more-significant data bits, with a modulo of 32 applied to pin number.
func (r *RegisterSm3pinctrlType) GetInbase() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm3pinctrlFieldInbaseMask) >> RegisterSm3pinctrlFieldInbaseShift)
}

// SetInbase The pin which is mapped to the least-significant bit of a state machine's IN data bus. Higher-numbered pins are mapped to consecutively more-significant data bits, with a modulo of 32 applied to pin number.
func (r *RegisterSm3pinctrlType) SetInbase(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm3pinctrlFieldInbaseMask)|(uint32(value)<<RegisterSm3pinctrlFieldInbaseShift))
}

const (
	RegisterSm3pinctrlFieldOutcountShift = 20
	RegisterSm3pinctrlFieldOutcountMask  = 0x3f00000
)

// GetOutcount The number of pins asserted by an OUT PINS, OUT PINDIRS or MOV PINS instruction. In the range 0 to 32 inclusive.
func (r *RegisterSm3pinctrlType) GetOutcount() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm3pinctrlFieldOutcountMask) >> RegisterSm3pinctrlFieldOutcountShift)
}

// SetOutcount The number of pins asserted by an OUT PINS, OUT PINDIRS or MOV PINS instruction. In the range 0 to 32 inclusive.
func (r *RegisterSm3pinctrlType) SetOutcount(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm3pinctrlFieldOutcountMask)|(uint32(value)<<RegisterSm3pinctrlFieldOutcountShift))
}

const (
	RegisterSm3pinctrlFieldSetcountShift = 26
	RegisterSm3pinctrlFieldSetcountMask  = 0x1c000000
)

// GetSetcount The number of pins asserted by a SET. In the range 0 to 5 inclusive.
func (r *RegisterSm3pinctrlType) GetSetcount() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm3pinctrlFieldSetcountMask) >> RegisterSm3pinctrlFieldSetcountShift)
}

// SetSetcount The number of pins asserted by a SET. In the range 0 to 5 inclusive.
func (r *RegisterSm3pinctrlType) SetSetcount(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm3pinctrlFieldSetcountMask)|(uint32(value)<<RegisterSm3pinctrlFieldSetcountShift))
}

const (
	RegisterSm3pinctrlFieldSidesetcountShift = 29
	RegisterSm3pinctrlFieldSidesetcountMask  = 0xe0000000
)

// GetSidesetcount The number of MSBs of the Delay/Side-set instruction field which are used for side-set. Inclusive of the enable bit, if present. Minimum of 0 (all delay bits, no side-set) and maximum of 5 (all side-set, no delay).
func (r *RegisterSm3pinctrlType) GetSidesetcount() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSm3pinctrlFieldSidesetcountMask) >> RegisterSm3pinctrlFieldSidesetcountShift)
}

// SetSidesetcount The number of MSBs of the Delay/Side-set instruction field which are used for side-set. Inclusive of the enable bit, if present. Minimum of 0 (all delay bits, no side-set) and maximum of 5 (all side-set, no delay).
func (r *RegisterSm3pinctrlType) SetSidesetcount(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSm3pinctrlFieldSidesetcountMask)|(uint32(value)<<RegisterSm3pinctrlFieldSidesetcountShift))
}

// RegisterRxf0putget0Type Direct read/write access to entry 0 of SM0's RX FIFO, if SHIFTCTRL_FJOIN_RX_PUT xor SHIFTCTRL_FJOIN_RX_GET is set.
type RegisterRxf0putget0Type uint32

func (r *RegisterRxf0putget0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxf0putget0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxf0putget0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxf0putget0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxf0putget0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxf0putget0FieldRxf0putget0Shift = 0
	RegisterRxf0putget0FieldRxf0putget0Mask  = 0xffffffff
)

func (r *RegisterRxf0putget0Type) GetRxf0putget0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRxf0putget0FieldRxf0putget0Mask) >> RegisterRxf0putget0FieldRxf0putget0Shift)
}

func (r *RegisterRxf0putget0Type) SetRxf0putget0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxf0putget0FieldRxf0putget0Mask)|(uint32(value)<<RegisterRxf0putget0FieldRxf0putget0Shift))
}

// RegisterRxf0putget1Type Direct read/write access to entry 1 of SM0's RX FIFO, if SHIFTCTRL_FJOIN_RX_PUT xor SHIFTCTRL_FJOIN_RX_GET is set.
type RegisterRxf0putget1Type uint32

func (r *RegisterRxf0putget1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxf0putget1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxf0putget1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxf0putget1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxf0putget1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxf0putget1FieldRxf0putget1Shift = 0
	RegisterRxf0putget1FieldRxf0putget1Mask  = 0xffffffff
)

func (r *RegisterRxf0putget1Type) GetRxf0putget1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRxf0putget1FieldRxf0putget1Mask) >> RegisterRxf0putget1FieldRxf0putget1Shift)
}

func (r *RegisterRxf0putget1Type) SetRxf0putget1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxf0putget1FieldRxf0putget1Mask)|(uint32(value)<<RegisterRxf0putget1FieldRxf0putget1Shift))
}

// RegisterRxf0putget2Type Direct read/write access to entry 2 of SM0's RX FIFO, if SHIFTCTRL_FJOIN_RX_PUT xor SHIFTCTRL_FJOIN_RX_GET is set.
type RegisterRxf0putget2Type uint32

func (r *RegisterRxf0putget2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxf0putget2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxf0putget2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxf0putget2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxf0putget2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxf0putget2FieldRxf0putget2Shift = 0
	RegisterRxf0putget2FieldRxf0putget2Mask  = 0xffffffff
)

func (r *RegisterRxf0putget2Type) GetRxf0putget2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRxf0putget2FieldRxf0putget2Mask) >> RegisterRxf0putget2FieldRxf0putget2Shift)
}

func (r *RegisterRxf0putget2Type) SetRxf0putget2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxf0putget2FieldRxf0putget2Mask)|(uint32(value)<<RegisterRxf0putget2FieldRxf0putget2Shift))
}

// RegisterRxf0putget3Type Direct read/write access to entry 3 of SM0's RX FIFO, if SHIFTCTRL_FJOIN_RX_PUT xor SHIFTCTRL_FJOIN_RX_GET is set.
type RegisterRxf0putget3Type uint32

func (r *RegisterRxf0putget3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxf0putget3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxf0putget3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxf0putget3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxf0putget3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxf0putget3FieldRxf0putget3Shift = 0
	RegisterRxf0putget3FieldRxf0putget3Mask  = 0xffffffff
)

func (r *RegisterRxf0putget3Type) GetRxf0putget3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRxf0putget3FieldRxf0putget3Mask) >> RegisterRxf0putget3FieldRxf0putget3Shift)
}

func (r *RegisterRxf0putget3Type) SetRxf0putget3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxf0putget3FieldRxf0putget3Mask)|(uint32(value)<<RegisterRxf0putget3FieldRxf0putget3Shift))
}

// RegisterRxf1putget0Type Direct read/write access to entry 0 of SM1's RX FIFO, if SHIFTCTRL_FJOIN_RX_PUT xor SHIFTCTRL_FJOIN_RX_GET is set.
type RegisterRxf1putget0Type uint32

func (r *RegisterRxf1putget0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxf1putget0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxf1putget0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxf1putget0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxf1putget0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxf1putget0FieldRxf1putget0Shift = 0
	RegisterRxf1putget0FieldRxf1putget0Mask  = 0xffffffff
)

func (r *RegisterRxf1putget0Type) GetRxf1putget0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRxf1putget0FieldRxf1putget0Mask) >> RegisterRxf1putget0FieldRxf1putget0Shift)
}

func (r *RegisterRxf1putget0Type) SetRxf1putget0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxf1putget0FieldRxf1putget0Mask)|(uint32(value)<<RegisterRxf1putget0FieldRxf1putget0Shift))
}

// RegisterRxf1putget1Type Direct read/write access to entry 1 of SM1's RX FIFO, if SHIFTCTRL_FJOIN_RX_PUT xor SHIFTCTRL_FJOIN_RX_GET is set.
type RegisterRxf1putget1Type uint32

func (r *RegisterRxf1putget1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxf1putget1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxf1putget1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxf1putget1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxf1putget1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxf1putget1FieldRxf1putget1Shift = 0
	RegisterRxf1putget1FieldRxf1putget1Mask  = 0xffffffff
)

func (r *RegisterRxf1putget1Type) GetRxf1putget1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRxf1putget1FieldRxf1putget1Mask) >> RegisterRxf1putget1FieldRxf1putget1Shift)
}

func (r *RegisterRxf1putget1Type) SetRxf1putget1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxf1putget1FieldRxf1putget1Mask)|(uint32(value)<<RegisterRxf1putget1FieldRxf1putget1Shift))
}

// RegisterRxf1putget2Type Direct read/write access to entry 2 of SM1's RX FIFO, if SHIFTCTRL_FJOIN_RX_PUT xor SHIFTCTRL_FJOIN_RX_GET is set.
type RegisterRxf1putget2Type uint32

func (r *RegisterRxf1putget2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxf1putget2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxf1putget2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxf1putget2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxf1putget2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxf1putget2FieldRxf1putget2Shift = 0
	RegisterRxf1putget2FieldRxf1putget2Mask  = 0xffffffff
)

func (r *RegisterRxf1putget2Type) GetRxf1putget2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRxf1putget2FieldRxf1putget2Mask) >> RegisterRxf1putget2FieldRxf1putget2Shift)
}

func (r *RegisterRxf1putget2Type) SetRxf1putget2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxf1putget2FieldRxf1putget2Mask)|(uint32(value)<<RegisterRxf1putget2FieldRxf1putget2Shift))
}

// RegisterRxf1putget3Type Direct read/write access to entry 3 of SM1's RX FIFO, if SHIFTCTRL_FJOIN_RX_PUT xor SHIFTCTRL_FJOIN_RX_GET is set.
type RegisterRxf1putget3Type uint32

func (r *RegisterRxf1putget3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxf1putget3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxf1putget3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxf1putget3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxf1putget3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxf1putget3FieldRxf1putget3Shift = 0
	RegisterRxf1putget3FieldRxf1putget3Mask  = 0xffffffff
)

func (r *RegisterRxf1putget3Type) GetRxf1putget3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRxf1putget3FieldRxf1putget3Mask) >> RegisterRxf1putget3FieldRxf1putget3Shift)
}

func (r *RegisterRxf1putget3Type) SetRxf1putget3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxf1putget3FieldRxf1putget3Mask)|(uint32(value)<<RegisterRxf1putget3FieldRxf1putget3Shift))
}

// RegisterRxf2putget0Type Direct read/write access to entry 0 of SM2's RX FIFO, if SHIFTCTRL_FJOIN_RX_PUT xor SHIFTCTRL_FJOIN_RX_GET is set.
type RegisterRxf2putget0Type uint32

func (r *RegisterRxf2putget0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxf2putget0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxf2putget0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxf2putget0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxf2putget0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxf2putget0FieldRxf2putget0Shift = 0
	RegisterRxf2putget0FieldRxf2putget0Mask  = 0xffffffff
)

func (r *RegisterRxf2putget0Type) GetRxf2putget0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRxf2putget0FieldRxf2putget0Mask) >> RegisterRxf2putget0FieldRxf2putget0Shift)
}

func (r *RegisterRxf2putget0Type) SetRxf2putget0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxf2putget0FieldRxf2putget0Mask)|(uint32(value)<<RegisterRxf2putget0FieldRxf2putget0Shift))
}

// RegisterRxf2putget1Type Direct read/write access to entry 1 of SM2's RX FIFO, if SHIFTCTRL_FJOIN_RX_PUT xor SHIFTCTRL_FJOIN_RX_GET is set.
type RegisterRxf2putget1Type uint32

func (r *RegisterRxf2putget1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxf2putget1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxf2putget1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxf2putget1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxf2putget1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxf2putget1FieldRxf2putget1Shift = 0
	RegisterRxf2putget1FieldRxf2putget1Mask  = 0xffffffff
)

func (r *RegisterRxf2putget1Type) GetRxf2putget1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRxf2putget1FieldRxf2putget1Mask) >> RegisterRxf2putget1FieldRxf2putget1Shift)
}

func (r *RegisterRxf2putget1Type) SetRxf2putget1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxf2putget1FieldRxf2putget1Mask)|(uint32(value)<<RegisterRxf2putget1FieldRxf2putget1Shift))
}

// RegisterRxf2putget2Type Direct read/write access to entry 2 of SM2's RX FIFO, if SHIFTCTRL_FJOIN_RX_PUT xor SHIFTCTRL_FJOIN_RX_GET is set.
type RegisterRxf2putget2Type uint32

func (r *RegisterRxf2putget2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxf2putget2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxf2putget2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxf2putget2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxf2putget2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxf2putget2FieldRxf2putget2Shift = 0
	RegisterRxf2putget2FieldRxf2putget2Mask  = 0xffffffff
)

func (r *RegisterRxf2putget2Type) GetRxf2putget2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRxf2putget2FieldRxf2putget2Mask) >> RegisterRxf2putget2FieldRxf2putget2Shift)
}

func (r *RegisterRxf2putget2Type) SetRxf2putget2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxf2putget2FieldRxf2putget2Mask)|(uint32(value)<<RegisterRxf2putget2FieldRxf2putget2Shift))
}

// RegisterRxf2putget3Type Direct read/write access to entry 3 of SM2's RX FIFO, if SHIFTCTRL_FJOIN_RX_PUT xor SHIFTCTRL_FJOIN_RX_GET is set.
type RegisterRxf2putget3Type uint32

func (r *RegisterRxf2putget3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxf2putget3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxf2putget3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxf2putget3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxf2putget3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxf2putget3FieldRxf2putget3Shift = 0
	RegisterRxf2putget3FieldRxf2putget3Mask  = 0xffffffff
)

func (r *RegisterRxf2putget3Type) GetRxf2putget3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRxf2putget3FieldRxf2putget3Mask) >> RegisterRxf2putget3FieldRxf2putget3Shift)
}

func (r *RegisterRxf2putget3Type) SetRxf2putget3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxf2putget3FieldRxf2putget3Mask)|(uint32(value)<<RegisterRxf2putget3FieldRxf2putget3Shift))
}

// RegisterRxf3putget0Type Direct read/write access to entry 0 of SM3's RX FIFO, if SHIFTCTRL_FJOIN_RX_PUT xor SHIFTCTRL_FJOIN_RX_GET is set.
type RegisterRxf3putget0Type uint32

func (r *RegisterRxf3putget0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxf3putget0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxf3putget0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxf3putget0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxf3putget0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxf3putget0FieldRxf3putget0Shift = 0
	RegisterRxf3putget0FieldRxf3putget0Mask  = 0xffffffff
)

func (r *RegisterRxf3putget0Type) GetRxf3putget0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRxf3putget0FieldRxf3putget0Mask) >> RegisterRxf3putget0FieldRxf3putget0Shift)
}

func (r *RegisterRxf3putget0Type) SetRxf3putget0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxf3putget0FieldRxf3putget0Mask)|(uint32(value)<<RegisterRxf3putget0FieldRxf3putget0Shift))
}

// RegisterRxf3putget1Type Direct read/write access to entry 1 of SM3's RX FIFO, if SHIFTCTRL_FJOIN_RX_PUT xor SHIFTCTRL_FJOIN_RX_GET is set.
type RegisterRxf3putget1Type uint32

func (r *RegisterRxf3putget1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxf3putget1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxf3putget1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxf3putget1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxf3putget1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxf3putget1FieldRxf3putget1Shift = 0
	RegisterRxf3putget1FieldRxf3putget1Mask  = 0xffffffff
)

func (r *RegisterRxf3putget1Type) GetRxf3putget1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRxf3putget1FieldRxf3putget1Mask) >> RegisterRxf3putget1FieldRxf3putget1Shift)
}

func (r *RegisterRxf3putget1Type) SetRxf3putget1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxf3putget1FieldRxf3putget1Mask)|(uint32(value)<<RegisterRxf3putget1FieldRxf3putget1Shift))
}

// RegisterRxf3putget2Type Direct read/write access to entry 2 of SM3's RX FIFO, if SHIFTCTRL_FJOIN_RX_PUT xor SHIFTCTRL_FJOIN_RX_GET is set.
type RegisterRxf3putget2Type uint32

func (r *RegisterRxf3putget2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxf3putget2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxf3putget2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxf3putget2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxf3putget2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxf3putget2FieldRxf3putget2Shift = 0
	RegisterRxf3putget2FieldRxf3putget2Mask  = 0xffffffff
)

func (r *RegisterRxf3putget2Type) GetRxf3putget2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRxf3putget2FieldRxf3putget2Mask) >> RegisterRxf3putget2FieldRxf3putget2Shift)
}

func (r *RegisterRxf3putget2Type) SetRxf3putget2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxf3putget2FieldRxf3putget2Mask)|(uint32(value)<<RegisterRxf3putget2FieldRxf3putget2Shift))
}

// RegisterRxf3putget3Type Direct read/write access to entry 3 of SM3's RX FIFO, if SHIFTCTRL_FJOIN_RX_PUT xor SHIFTCTRL_FJOIN_RX_GET is set.
type RegisterRxf3putget3Type uint32

func (r *RegisterRxf3putget3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxf3putget3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxf3putget3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxf3putget3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxf3putget3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxf3putget3FieldRxf3putget3Shift = 0
	RegisterRxf3putget3FieldRxf3putget3Mask  = 0xffffffff
)

func (r *RegisterRxf3putget3Type) GetRxf3putget3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRxf3putget3FieldRxf3putget3Mask) >> RegisterRxf3putget3FieldRxf3putget3Shift)
}

func (r *RegisterRxf3putget3Type) SetRxf3putget3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxf3putget3FieldRxf3putget3Mask)|(uint32(value)<<RegisterRxf3putget3FieldRxf3putget3Shift))
}

// RegisterGpiobaseType Relocate GPIO 0 (from PIO's point of view) in the system GPIO numbering, to access more than 32 GPIOs from PIO. Only the values 0 and 16 are supported (only bit 4 is writable).
type RegisterGpiobaseType uint32

func (r *RegisterGpiobaseType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpiobaseType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpiobaseType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpiobaseType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpiobaseType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpiobaseFieldGpiobaseShift = 4
	RegisterGpiobaseFieldGpiobaseMask  = 0x10
)

func (r *RegisterGpiobaseType) GetGpiobase() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpiobaseFieldGpiobaseMask) != 0
}

func (r *RegisterGpiobaseType) SetGpiobase(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpiobaseFieldGpiobaseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpiobaseFieldGpiobaseMask)
	}
}

// RegisterIntrType Raw Interrupts
type RegisterIntrType uint32

func (r *RegisterIntrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntrFieldSm0rxnemptyShift = 0
	RegisterIntrFieldSm0rxnemptyMask  = 0x1
)

func (r *RegisterIntrType) GetSm0rxnempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldSm0rxnemptyMask) != 0
}

const (
	RegisterIntrFieldSm1rxnemptyShift = 1
	RegisterIntrFieldSm1rxnemptyMask  = 0x2
)

func (r *RegisterIntrType) GetSm1rxnempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldSm1rxnemptyMask) != 0
}

const (
	RegisterIntrFieldSm2rxnemptyShift = 2
	RegisterIntrFieldSm2rxnemptyMask  = 0x4
)

func (r *RegisterIntrType) GetSm2rxnempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldSm2rxnemptyMask) != 0
}

const (
	RegisterIntrFieldSm3rxnemptyShift = 3
	RegisterIntrFieldSm3rxnemptyMask  = 0x8
)

func (r *RegisterIntrType) GetSm3rxnempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldSm3rxnemptyMask) != 0
}

const (
	RegisterIntrFieldSm0txnfullShift = 4
	RegisterIntrFieldSm0txnfullMask  = 0x10
)

func (r *RegisterIntrType) GetSm0txnfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldSm0txnfullMask) != 0
}

const (
	RegisterIntrFieldSm1txnfullShift = 5
	RegisterIntrFieldSm1txnfullMask  = 0x20
)

func (r *RegisterIntrType) GetSm1txnfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldSm1txnfullMask) != 0
}

const (
	RegisterIntrFieldSm2txnfullShift = 6
	RegisterIntrFieldSm2txnfullMask  = 0x40
)

func (r *RegisterIntrType) GetSm2txnfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldSm2txnfullMask) != 0
}

const (
	RegisterIntrFieldSm3txnfullShift = 7
	RegisterIntrFieldSm3txnfullMask  = 0x80
)

func (r *RegisterIntrType) GetSm3txnfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldSm3txnfullMask) != 0
}

const (
	RegisterIntrFieldSm0Shift = 8
	RegisterIntrFieldSm0Mask  = 0x100
)

func (r *RegisterIntrType) GetSm0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldSm0Mask) != 0
}

const (
	RegisterIntrFieldSm1Shift = 9
	RegisterIntrFieldSm1Mask  = 0x200
)

func (r *RegisterIntrType) GetSm1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldSm1Mask) != 0
}

const (
	RegisterIntrFieldSm2Shift = 10
	RegisterIntrFieldSm2Mask  = 0x400
)

func (r *RegisterIntrType) GetSm2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldSm2Mask) != 0
}

const (
	RegisterIntrFieldSm3Shift = 11
	RegisterIntrFieldSm3Mask  = 0x800
)

func (r *RegisterIntrType) GetSm3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldSm3Mask) != 0
}

const (
	RegisterIntrFieldSm4Shift = 12
	RegisterIntrFieldSm4Mask  = 0x1000
)

func (r *RegisterIntrType) GetSm4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldSm4Mask) != 0
}

const (
	RegisterIntrFieldSm5Shift = 13
	RegisterIntrFieldSm5Mask  = 0x2000
)

func (r *RegisterIntrType) GetSm5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldSm5Mask) != 0
}

const (
	RegisterIntrFieldSm6Shift = 14
	RegisterIntrFieldSm6Mask  = 0x4000
)

func (r *RegisterIntrType) GetSm6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldSm6Mask) != 0
}

const (
	RegisterIntrFieldSm7Shift = 15
	RegisterIntrFieldSm7Mask  = 0x8000
)

func (r *RegisterIntrType) GetSm7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldSm7Mask) != 0
}

// RegisterIrq0inteType Interrupt Enable for irq0
type RegisterIrq0inteType uint32

func (r *RegisterIrq0inteType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIrq0inteType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIrq0inteType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIrq0inteType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIrq0inteType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIrq0inteFieldSm0rxnemptyShift = 0
	RegisterIrq0inteFieldSm0rxnemptyMask  = 0x1
)

func (r *RegisterIrq0inteType) GetSm0rxnempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0inteFieldSm0rxnemptyMask) != 0
}

func (r *RegisterIrq0inteType) SetSm0rxnempty(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0inteFieldSm0rxnemptyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0inteFieldSm0rxnemptyMask)
	}
}

const (
	RegisterIrq0inteFieldSm1rxnemptyShift = 1
	RegisterIrq0inteFieldSm1rxnemptyMask  = 0x2
)

func (r *RegisterIrq0inteType) GetSm1rxnempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0inteFieldSm1rxnemptyMask) != 0
}

func (r *RegisterIrq0inteType) SetSm1rxnempty(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0inteFieldSm1rxnemptyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0inteFieldSm1rxnemptyMask)
	}
}

const (
	RegisterIrq0inteFieldSm2rxnemptyShift = 2
	RegisterIrq0inteFieldSm2rxnemptyMask  = 0x4
)

func (r *RegisterIrq0inteType) GetSm2rxnempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0inteFieldSm2rxnemptyMask) != 0
}

func (r *RegisterIrq0inteType) SetSm2rxnempty(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0inteFieldSm2rxnemptyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0inteFieldSm2rxnemptyMask)
	}
}

const (
	RegisterIrq0inteFieldSm3rxnemptyShift = 3
	RegisterIrq0inteFieldSm3rxnemptyMask  = 0x8
)

func (r *RegisterIrq0inteType) GetSm3rxnempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0inteFieldSm3rxnemptyMask) != 0
}

func (r *RegisterIrq0inteType) SetSm3rxnempty(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0inteFieldSm3rxnemptyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0inteFieldSm3rxnemptyMask)
	}
}

const (
	RegisterIrq0inteFieldSm0txnfullShift = 4
	RegisterIrq0inteFieldSm0txnfullMask  = 0x10
)

func (r *RegisterIrq0inteType) GetSm0txnfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0inteFieldSm0txnfullMask) != 0
}

func (r *RegisterIrq0inteType) SetSm0txnfull(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0inteFieldSm0txnfullMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0inteFieldSm0txnfullMask)
	}
}

const (
	RegisterIrq0inteFieldSm1txnfullShift = 5
	RegisterIrq0inteFieldSm1txnfullMask  = 0x20
)

func (r *RegisterIrq0inteType) GetSm1txnfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0inteFieldSm1txnfullMask) != 0
}

func (r *RegisterIrq0inteType) SetSm1txnfull(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0inteFieldSm1txnfullMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0inteFieldSm1txnfullMask)
	}
}

const (
	RegisterIrq0inteFieldSm2txnfullShift = 6
	RegisterIrq0inteFieldSm2txnfullMask  = 0x40
)

func (r *RegisterIrq0inteType) GetSm2txnfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0inteFieldSm2txnfullMask) != 0
}

func (r *RegisterIrq0inteType) SetSm2txnfull(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0inteFieldSm2txnfullMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0inteFieldSm2txnfullMask)
	}
}

const (
	RegisterIrq0inteFieldSm3txnfullShift = 7
	RegisterIrq0inteFieldSm3txnfullMask  = 0x80
)

func (r *RegisterIrq0inteType) GetSm3txnfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0inteFieldSm3txnfullMask) != 0
}

func (r *RegisterIrq0inteType) SetSm3txnfull(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0inteFieldSm3txnfullMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0inteFieldSm3txnfullMask)
	}
}

const (
	RegisterIrq0inteFieldSm0Shift = 8
	RegisterIrq0inteFieldSm0Mask  = 0x100
)

func (r *RegisterIrq0inteType) GetSm0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0inteFieldSm0Mask) != 0
}

func (r *RegisterIrq0inteType) SetSm0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0inteFieldSm0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0inteFieldSm0Mask)
	}
}

const (
	RegisterIrq0inteFieldSm1Shift = 9
	RegisterIrq0inteFieldSm1Mask  = 0x200
)

func (r *RegisterIrq0inteType) GetSm1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0inteFieldSm1Mask) != 0
}

func (r *RegisterIrq0inteType) SetSm1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0inteFieldSm1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0inteFieldSm1Mask)
	}
}

const (
	RegisterIrq0inteFieldSm2Shift = 10
	RegisterIrq0inteFieldSm2Mask  = 0x400
)

func (r *RegisterIrq0inteType) GetSm2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0inteFieldSm2Mask) != 0
}

func (r *RegisterIrq0inteType) SetSm2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0inteFieldSm2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0inteFieldSm2Mask)
	}
}

const (
	RegisterIrq0inteFieldSm3Shift = 11
	RegisterIrq0inteFieldSm3Mask  = 0x800
)

func (r *RegisterIrq0inteType) GetSm3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0inteFieldSm3Mask) != 0
}

func (r *RegisterIrq0inteType) SetSm3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0inteFieldSm3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0inteFieldSm3Mask)
	}
}

const (
	RegisterIrq0inteFieldSm4Shift = 12
	RegisterIrq0inteFieldSm4Mask  = 0x1000
)

func (r *RegisterIrq0inteType) GetSm4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0inteFieldSm4Mask) != 0
}

func (r *RegisterIrq0inteType) SetSm4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0inteFieldSm4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0inteFieldSm4Mask)
	}
}

const (
	RegisterIrq0inteFieldSm5Shift = 13
	RegisterIrq0inteFieldSm5Mask  = 0x2000
)

func (r *RegisterIrq0inteType) GetSm5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0inteFieldSm5Mask) != 0
}

func (r *RegisterIrq0inteType) SetSm5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0inteFieldSm5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0inteFieldSm5Mask)
	}
}

const (
	RegisterIrq0inteFieldSm6Shift = 14
	RegisterIrq0inteFieldSm6Mask  = 0x4000
)

func (r *RegisterIrq0inteType) GetSm6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0inteFieldSm6Mask) != 0
}

func (r *RegisterIrq0inteType) SetSm6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0inteFieldSm6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0inteFieldSm6Mask)
	}
}

const (
	RegisterIrq0inteFieldSm7Shift = 15
	RegisterIrq0inteFieldSm7Mask  = 0x8000
)

func (r *RegisterIrq0inteType) GetSm7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0inteFieldSm7Mask) != 0
}

func (r *RegisterIrq0inteType) SetSm7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0inteFieldSm7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0inteFieldSm7Mask)
	}
}

// RegisterIrq0intfType Interrupt Force for irq0
type RegisterIrq0intfType uint32

func (r *RegisterIrq0intfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIrq0intfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIrq0intfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIrq0intfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIrq0intfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIrq0intfFieldSm0rxnemptyShift = 0
	RegisterIrq0intfFieldSm0rxnemptyMask  = 0x1
)

func (r *RegisterIrq0intfType) GetSm0rxnempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intfFieldSm0rxnemptyMask) != 0
}

func (r *RegisterIrq0intfType) SetSm0rxnempty(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0intfFieldSm0rxnemptyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0intfFieldSm0rxnemptyMask)
	}
}

const (
	RegisterIrq0intfFieldSm1rxnemptyShift = 1
	RegisterIrq0intfFieldSm1rxnemptyMask  = 0x2
)

func (r *RegisterIrq0intfType) GetSm1rxnempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intfFieldSm1rxnemptyMask) != 0
}

func (r *RegisterIrq0intfType) SetSm1rxnempty(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0intfFieldSm1rxnemptyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0intfFieldSm1rxnemptyMask)
	}
}

const (
	RegisterIrq0intfFieldSm2rxnemptyShift = 2
	RegisterIrq0intfFieldSm2rxnemptyMask  = 0x4
)

func (r *RegisterIrq0intfType) GetSm2rxnempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intfFieldSm2rxnemptyMask) != 0
}

func (r *RegisterIrq0intfType) SetSm2rxnempty(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0intfFieldSm2rxnemptyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0intfFieldSm2rxnemptyMask)
	}
}

const (
	RegisterIrq0intfFieldSm3rxnemptyShift = 3
	RegisterIrq0intfFieldSm3rxnemptyMask  = 0x8
)

func (r *RegisterIrq0intfType) GetSm3rxnempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intfFieldSm3rxnemptyMask) != 0
}

func (r *RegisterIrq0intfType) SetSm3rxnempty(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0intfFieldSm3rxnemptyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0intfFieldSm3rxnemptyMask)
	}
}

const (
	RegisterIrq0intfFieldSm0txnfullShift = 4
	RegisterIrq0intfFieldSm0txnfullMask  = 0x10
)

func (r *RegisterIrq0intfType) GetSm0txnfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intfFieldSm0txnfullMask) != 0
}

func (r *RegisterIrq0intfType) SetSm0txnfull(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0intfFieldSm0txnfullMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0intfFieldSm0txnfullMask)
	}
}

const (
	RegisterIrq0intfFieldSm1txnfullShift = 5
	RegisterIrq0intfFieldSm1txnfullMask  = 0x20
)

func (r *RegisterIrq0intfType) GetSm1txnfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intfFieldSm1txnfullMask) != 0
}

func (r *RegisterIrq0intfType) SetSm1txnfull(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0intfFieldSm1txnfullMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0intfFieldSm1txnfullMask)
	}
}

const (
	RegisterIrq0intfFieldSm2txnfullShift = 6
	RegisterIrq0intfFieldSm2txnfullMask  = 0x40
)

func (r *RegisterIrq0intfType) GetSm2txnfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intfFieldSm2txnfullMask) != 0
}

func (r *RegisterIrq0intfType) SetSm2txnfull(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0intfFieldSm2txnfullMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0intfFieldSm2txnfullMask)
	}
}

const (
	RegisterIrq0intfFieldSm3txnfullShift = 7
	RegisterIrq0intfFieldSm3txnfullMask  = 0x80
)

func (r *RegisterIrq0intfType) GetSm3txnfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intfFieldSm3txnfullMask) != 0
}

func (r *RegisterIrq0intfType) SetSm3txnfull(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0intfFieldSm3txnfullMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0intfFieldSm3txnfullMask)
	}
}

const (
	RegisterIrq0intfFieldSm0Shift = 8
	RegisterIrq0intfFieldSm0Mask  = 0x100
)

func (r *RegisterIrq0intfType) GetSm0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intfFieldSm0Mask) != 0
}

func (r *RegisterIrq0intfType) SetSm0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0intfFieldSm0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0intfFieldSm0Mask)
	}
}

const (
	RegisterIrq0intfFieldSm1Shift = 9
	RegisterIrq0intfFieldSm1Mask  = 0x200
)

func (r *RegisterIrq0intfType) GetSm1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intfFieldSm1Mask) != 0
}

func (r *RegisterIrq0intfType) SetSm1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0intfFieldSm1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0intfFieldSm1Mask)
	}
}

const (
	RegisterIrq0intfFieldSm2Shift = 10
	RegisterIrq0intfFieldSm2Mask  = 0x400
)

func (r *RegisterIrq0intfType) GetSm2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intfFieldSm2Mask) != 0
}

func (r *RegisterIrq0intfType) SetSm2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0intfFieldSm2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0intfFieldSm2Mask)
	}
}

const (
	RegisterIrq0intfFieldSm3Shift = 11
	RegisterIrq0intfFieldSm3Mask  = 0x800
)

func (r *RegisterIrq0intfType) GetSm3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intfFieldSm3Mask) != 0
}

func (r *RegisterIrq0intfType) SetSm3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0intfFieldSm3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0intfFieldSm3Mask)
	}
}

const (
	RegisterIrq0intfFieldSm4Shift = 12
	RegisterIrq0intfFieldSm4Mask  = 0x1000
)

func (r *RegisterIrq0intfType) GetSm4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intfFieldSm4Mask) != 0
}

func (r *RegisterIrq0intfType) SetSm4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0intfFieldSm4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0intfFieldSm4Mask)
	}
}

const (
	RegisterIrq0intfFieldSm5Shift = 13
	RegisterIrq0intfFieldSm5Mask  = 0x2000
)

func (r *RegisterIrq0intfType) GetSm5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intfFieldSm5Mask) != 0
}

func (r *RegisterIrq0intfType) SetSm5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0intfFieldSm5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0intfFieldSm5Mask)
	}
}

const (
	RegisterIrq0intfFieldSm6Shift = 14
	RegisterIrq0intfFieldSm6Mask  = 0x4000
)

func (r *RegisterIrq0intfType) GetSm6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intfFieldSm6Mask) != 0
}

func (r *RegisterIrq0intfType) SetSm6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0intfFieldSm6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0intfFieldSm6Mask)
	}
}

const (
	RegisterIrq0intfFieldSm7Shift = 15
	RegisterIrq0intfFieldSm7Mask  = 0x8000
)

func (r *RegisterIrq0intfType) GetSm7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intfFieldSm7Mask) != 0
}

func (r *RegisterIrq0intfType) SetSm7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq0intfFieldSm7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq0intfFieldSm7Mask)
	}
}

// RegisterIrq0intsType Interrupt status after masking & forcing for irq0
type RegisterIrq0intsType uint32

func (r *RegisterIrq0intsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIrq0intsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIrq0intsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIrq0intsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIrq0intsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIrq0intsFieldSm0rxnemptyShift = 0
	RegisterIrq0intsFieldSm0rxnemptyMask  = 0x1
)

func (r *RegisterIrq0intsType) GetSm0rxnempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intsFieldSm0rxnemptyMask) != 0
}

const (
	RegisterIrq0intsFieldSm1rxnemptyShift = 1
	RegisterIrq0intsFieldSm1rxnemptyMask  = 0x2
)

func (r *RegisterIrq0intsType) GetSm1rxnempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intsFieldSm1rxnemptyMask) != 0
}

const (
	RegisterIrq0intsFieldSm2rxnemptyShift = 2
	RegisterIrq0intsFieldSm2rxnemptyMask  = 0x4
)

func (r *RegisterIrq0intsType) GetSm2rxnempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intsFieldSm2rxnemptyMask) != 0
}

const (
	RegisterIrq0intsFieldSm3rxnemptyShift = 3
	RegisterIrq0intsFieldSm3rxnemptyMask  = 0x8
)

func (r *RegisterIrq0intsType) GetSm3rxnempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intsFieldSm3rxnemptyMask) != 0
}

const (
	RegisterIrq0intsFieldSm0txnfullShift = 4
	RegisterIrq0intsFieldSm0txnfullMask  = 0x10
)

func (r *RegisterIrq0intsType) GetSm0txnfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intsFieldSm0txnfullMask) != 0
}

const (
	RegisterIrq0intsFieldSm1txnfullShift = 5
	RegisterIrq0intsFieldSm1txnfullMask  = 0x20
)

func (r *RegisterIrq0intsType) GetSm1txnfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intsFieldSm1txnfullMask) != 0
}

const (
	RegisterIrq0intsFieldSm2txnfullShift = 6
	RegisterIrq0intsFieldSm2txnfullMask  = 0x40
)

func (r *RegisterIrq0intsType) GetSm2txnfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intsFieldSm2txnfullMask) != 0
}

const (
	RegisterIrq0intsFieldSm3txnfullShift = 7
	RegisterIrq0intsFieldSm3txnfullMask  = 0x80
)

func (r *RegisterIrq0intsType) GetSm3txnfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intsFieldSm3txnfullMask) != 0
}

const (
	RegisterIrq0intsFieldSm0Shift = 8
	RegisterIrq0intsFieldSm0Mask  = 0x100
)

func (r *RegisterIrq0intsType) GetSm0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intsFieldSm0Mask) != 0
}

const (
	RegisterIrq0intsFieldSm1Shift = 9
	RegisterIrq0intsFieldSm1Mask  = 0x200
)

func (r *RegisterIrq0intsType) GetSm1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intsFieldSm1Mask) != 0
}

const (
	RegisterIrq0intsFieldSm2Shift = 10
	RegisterIrq0intsFieldSm2Mask  = 0x400
)

func (r *RegisterIrq0intsType) GetSm2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intsFieldSm2Mask) != 0
}

const (
	RegisterIrq0intsFieldSm3Shift = 11
	RegisterIrq0intsFieldSm3Mask  = 0x800
)

func (r *RegisterIrq0intsType) GetSm3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intsFieldSm3Mask) != 0
}

const (
	RegisterIrq0intsFieldSm4Shift = 12
	RegisterIrq0intsFieldSm4Mask  = 0x1000
)

func (r *RegisterIrq0intsType) GetSm4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intsFieldSm4Mask) != 0
}

const (
	RegisterIrq0intsFieldSm5Shift = 13
	RegisterIrq0intsFieldSm5Mask  = 0x2000
)

func (r *RegisterIrq0intsType) GetSm5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intsFieldSm5Mask) != 0
}

const (
	RegisterIrq0intsFieldSm6Shift = 14
	RegisterIrq0intsFieldSm6Mask  = 0x4000
)

func (r *RegisterIrq0intsType) GetSm6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intsFieldSm6Mask) != 0
}

const (
	RegisterIrq0intsFieldSm7Shift = 15
	RegisterIrq0intsFieldSm7Mask  = 0x8000
)

func (r *RegisterIrq0intsType) GetSm7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq0intsFieldSm7Mask) != 0
}

// RegisterIrq1inteType Interrupt Enable for irq1
type RegisterIrq1inteType uint32

func (r *RegisterIrq1inteType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIrq1inteType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIrq1inteType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIrq1inteType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIrq1inteType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIrq1inteFieldSm0rxnemptyShift = 0
	RegisterIrq1inteFieldSm0rxnemptyMask  = 0x1
)

func (r *RegisterIrq1inteType) GetSm0rxnempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1inteFieldSm0rxnemptyMask) != 0
}

func (r *RegisterIrq1inteType) SetSm0rxnempty(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1inteFieldSm0rxnemptyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1inteFieldSm0rxnemptyMask)
	}
}

const (
	RegisterIrq1inteFieldSm1rxnemptyShift = 1
	RegisterIrq1inteFieldSm1rxnemptyMask  = 0x2
)

func (r *RegisterIrq1inteType) GetSm1rxnempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1inteFieldSm1rxnemptyMask) != 0
}

func (r *RegisterIrq1inteType) SetSm1rxnempty(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1inteFieldSm1rxnemptyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1inteFieldSm1rxnemptyMask)
	}
}

const (
	RegisterIrq1inteFieldSm2rxnemptyShift = 2
	RegisterIrq1inteFieldSm2rxnemptyMask  = 0x4
)

func (r *RegisterIrq1inteType) GetSm2rxnempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1inteFieldSm2rxnemptyMask) != 0
}

func (r *RegisterIrq1inteType) SetSm2rxnempty(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1inteFieldSm2rxnemptyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1inteFieldSm2rxnemptyMask)
	}
}

const (
	RegisterIrq1inteFieldSm3rxnemptyShift = 3
	RegisterIrq1inteFieldSm3rxnemptyMask  = 0x8
)

func (r *RegisterIrq1inteType) GetSm3rxnempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1inteFieldSm3rxnemptyMask) != 0
}

func (r *RegisterIrq1inteType) SetSm3rxnempty(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1inteFieldSm3rxnemptyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1inteFieldSm3rxnemptyMask)
	}
}

const (
	RegisterIrq1inteFieldSm0txnfullShift = 4
	RegisterIrq1inteFieldSm0txnfullMask  = 0x10
)

func (r *RegisterIrq1inteType) GetSm0txnfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1inteFieldSm0txnfullMask) != 0
}

func (r *RegisterIrq1inteType) SetSm0txnfull(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1inteFieldSm0txnfullMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1inteFieldSm0txnfullMask)
	}
}

const (
	RegisterIrq1inteFieldSm1txnfullShift = 5
	RegisterIrq1inteFieldSm1txnfullMask  = 0x20
)

func (r *RegisterIrq1inteType) GetSm1txnfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1inteFieldSm1txnfullMask) != 0
}

func (r *RegisterIrq1inteType) SetSm1txnfull(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1inteFieldSm1txnfullMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1inteFieldSm1txnfullMask)
	}
}

const (
	RegisterIrq1inteFieldSm2txnfullShift = 6
	RegisterIrq1inteFieldSm2txnfullMask  = 0x40
)

func (r *RegisterIrq1inteType) GetSm2txnfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1inteFieldSm2txnfullMask) != 0
}

func (r *RegisterIrq1inteType) SetSm2txnfull(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1inteFieldSm2txnfullMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1inteFieldSm2txnfullMask)
	}
}

const (
	RegisterIrq1inteFieldSm3txnfullShift = 7
	RegisterIrq1inteFieldSm3txnfullMask  = 0x80
)

func (r *RegisterIrq1inteType) GetSm3txnfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1inteFieldSm3txnfullMask) != 0
}

func (r *RegisterIrq1inteType) SetSm3txnfull(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1inteFieldSm3txnfullMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1inteFieldSm3txnfullMask)
	}
}

const (
	RegisterIrq1inteFieldSm0Shift = 8
	RegisterIrq1inteFieldSm0Mask  = 0x100
)

func (r *RegisterIrq1inteType) GetSm0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1inteFieldSm0Mask) != 0
}

func (r *RegisterIrq1inteType) SetSm0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1inteFieldSm0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1inteFieldSm0Mask)
	}
}

const (
	RegisterIrq1inteFieldSm1Shift = 9
	RegisterIrq1inteFieldSm1Mask  = 0x200
)

func (r *RegisterIrq1inteType) GetSm1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1inteFieldSm1Mask) != 0
}

func (r *RegisterIrq1inteType) SetSm1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1inteFieldSm1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1inteFieldSm1Mask)
	}
}

const (
	RegisterIrq1inteFieldSm2Shift = 10
	RegisterIrq1inteFieldSm2Mask  = 0x400
)

func (r *RegisterIrq1inteType) GetSm2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1inteFieldSm2Mask) != 0
}

func (r *RegisterIrq1inteType) SetSm2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1inteFieldSm2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1inteFieldSm2Mask)
	}
}

const (
	RegisterIrq1inteFieldSm3Shift = 11
	RegisterIrq1inteFieldSm3Mask  = 0x800
)

func (r *RegisterIrq1inteType) GetSm3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1inteFieldSm3Mask) != 0
}

func (r *RegisterIrq1inteType) SetSm3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1inteFieldSm3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1inteFieldSm3Mask)
	}
}

const (
	RegisterIrq1inteFieldSm4Shift = 12
	RegisterIrq1inteFieldSm4Mask  = 0x1000
)

func (r *RegisterIrq1inteType) GetSm4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1inteFieldSm4Mask) != 0
}

func (r *RegisterIrq1inteType) SetSm4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1inteFieldSm4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1inteFieldSm4Mask)
	}
}

const (
	RegisterIrq1inteFieldSm5Shift = 13
	RegisterIrq1inteFieldSm5Mask  = 0x2000
)

func (r *RegisterIrq1inteType) GetSm5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1inteFieldSm5Mask) != 0
}

func (r *RegisterIrq1inteType) SetSm5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1inteFieldSm5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1inteFieldSm5Mask)
	}
}

const (
	RegisterIrq1inteFieldSm6Shift = 14
	RegisterIrq1inteFieldSm6Mask  = 0x4000
)

func (r *RegisterIrq1inteType) GetSm6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1inteFieldSm6Mask) != 0
}

func (r *RegisterIrq1inteType) SetSm6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1inteFieldSm6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1inteFieldSm6Mask)
	}
}

const (
	RegisterIrq1inteFieldSm7Shift = 15
	RegisterIrq1inteFieldSm7Mask  = 0x8000
)

func (r *RegisterIrq1inteType) GetSm7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1inteFieldSm7Mask) != 0
}

func (r *RegisterIrq1inteType) SetSm7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1inteFieldSm7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1inteFieldSm7Mask)
	}
}

// RegisterIrq1intfType Interrupt Force for irq1
type RegisterIrq1intfType uint32

func (r *RegisterIrq1intfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIrq1intfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIrq1intfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIrq1intfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIrq1intfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIrq1intfFieldSm0rxnemptyShift = 0
	RegisterIrq1intfFieldSm0rxnemptyMask  = 0x1
)

func (r *RegisterIrq1intfType) GetSm0rxnempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intfFieldSm0rxnemptyMask) != 0
}

func (r *RegisterIrq1intfType) SetSm0rxnempty(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1intfFieldSm0rxnemptyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1intfFieldSm0rxnemptyMask)
	}
}

const (
	RegisterIrq1intfFieldSm1rxnemptyShift = 1
	RegisterIrq1intfFieldSm1rxnemptyMask  = 0x2
)

func (r *RegisterIrq1intfType) GetSm1rxnempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intfFieldSm1rxnemptyMask) != 0
}

func (r *RegisterIrq1intfType) SetSm1rxnempty(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1intfFieldSm1rxnemptyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1intfFieldSm1rxnemptyMask)
	}
}

const (
	RegisterIrq1intfFieldSm2rxnemptyShift = 2
	RegisterIrq1intfFieldSm2rxnemptyMask  = 0x4
)

func (r *RegisterIrq1intfType) GetSm2rxnempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intfFieldSm2rxnemptyMask) != 0
}

func (r *RegisterIrq1intfType) SetSm2rxnempty(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1intfFieldSm2rxnemptyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1intfFieldSm2rxnemptyMask)
	}
}

const (
	RegisterIrq1intfFieldSm3rxnemptyShift = 3
	RegisterIrq1intfFieldSm3rxnemptyMask  = 0x8
)

func (r *RegisterIrq1intfType) GetSm3rxnempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intfFieldSm3rxnemptyMask) != 0
}

func (r *RegisterIrq1intfType) SetSm3rxnempty(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1intfFieldSm3rxnemptyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1intfFieldSm3rxnemptyMask)
	}
}

const (
	RegisterIrq1intfFieldSm0txnfullShift = 4
	RegisterIrq1intfFieldSm0txnfullMask  = 0x10
)

func (r *RegisterIrq1intfType) GetSm0txnfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intfFieldSm0txnfullMask) != 0
}

func (r *RegisterIrq1intfType) SetSm0txnfull(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1intfFieldSm0txnfullMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1intfFieldSm0txnfullMask)
	}
}

const (
	RegisterIrq1intfFieldSm1txnfullShift = 5
	RegisterIrq1intfFieldSm1txnfullMask  = 0x20
)

func (r *RegisterIrq1intfType) GetSm1txnfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intfFieldSm1txnfullMask) != 0
}

func (r *RegisterIrq1intfType) SetSm1txnfull(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1intfFieldSm1txnfullMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1intfFieldSm1txnfullMask)
	}
}

const (
	RegisterIrq1intfFieldSm2txnfullShift = 6
	RegisterIrq1intfFieldSm2txnfullMask  = 0x40
)

func (r *RegisterIrq1intfType) GetSm2txnfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intfFieldSm2txnfullMask) != 0
}

func (r *RegisterIrq1intfType) SetSm2txnfull(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1intfFieldSm2txnfullMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1intfFieldSm2txnfullMask)
	}
}

const (
	RegisterIrq1intfFieldSm3txnfullShift = 7
	RegisterIrq1intfFieldSm3txnfullMask  = 0x80
)

func (r *RegisterIrq1intfType) GetSm3txnfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intfFieldSm3txnfullMask) != 0
}

func (r *RegisterIrq1intfType) SetSm3txnfull(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1intfFieldSm3txnfullMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1intfFieldSm3txnfullMask)
	}
}

const (
	RegisterIrq1intfFieldSm0Shift = 8
	RegisterIrq1intfFieldSm0Mask  = 0x100
)

func (r *RegisterIrq1intfType) GetSm0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intfFieldSm0Mask) != 0
}

func (r *RegisterIrq1intfType) SetSm0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1intfFieldSm0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1intfFieldSm0Mask)
	}
}

const (
	RegisterIrq1intfFieldSm1Shift = 9
	RegisterIrq1intfFieldSm1Mask  = 0x200
)

func (r *RegisterIrq1intfType) GetSm1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intfFieldSm1Mask) != 0
}

func (r *RegisterIrq1intfType) SetSm1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1intfFieldSm1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1intfFieldSm1Mask)
	}
}

const (
	RegisterIrq1intfFieldSm2Shift = 10
	RegisterIrq1intfFieldSm2Mask  = 0x400
)

func (r *RegisterIrq1intfType) GetSm2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intfFieldSm2Mask) != 0
}

func (r *RegisterIrq1intfType) SetSm2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1intfFieldSm2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1intfFieldSm2Mask)
	}
}

const (
	RegisterIrq1intfFieldSm3Shift = 11
	RegisterIrq1intfFieldSm3Mask  = 0x800
)

func (r *RegisterIrq1intfType) GetSm3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intfFieldSm3Mask) != 0
}

func (r *RegisterIrq1intfType) SetSm3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1intfFieldSm3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1intfFieldSm3Mask)
	}
}

const (
	RegisterIrq1intfFieldSm4Shift = 12
	RegisterIrq1intfFieldSm4Mask  = 0x1000
)

func (r *RegisterIrq1intfType) GetSm4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intfFieldSm4Mask) != 0
}

func (r *RegisterIrq1intfType) SetSm4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1intfFieldSm4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1intfFieldSm4Mask)
	}
}

const (
	RegisterIrq1intfFieldSm5Shift = 13
	RegisterIrq1intfFieldSm5Mask  = 0x2000
)

func (r *RegisterIrq1intfType) GetSm5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intfFieldSm5Mask) != 0
}

func (r *RegisterIrq1intfType) SetSm5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1intfFieldSm5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1intfFieldSm5Mask)
	}
}

const (
	RegisterIrq1intfFieldSm6Shift = 14
	RegisterIrq1intfFieldSm6Mask  = 0x4000
)

func (r *RegisterIrq1intfType) GetSm6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intfFieldSm6Mask) != 0
}

func (r *RegisterIrq1intfType) SetSm6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1intfFieldSm6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1intfFieldSm6Mask)
	}
}

const (
	RegisterIrq1intfFieldSm7Shift = 15
	RegisterIrq1intfFieldSm7Mask  = 0x8000
)

func (r *RegisterIrq1intfType) GetSm7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intfFieldSm7Mask) != 0
}

func (r *RegisterIrq1intfType) SetSm7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIrq1intfFieldSm7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIrq1intfFieldSm7Mask)
	}
}

// RegisterIrq1intsType Interrupt status after masking & forcing for irq1
type RegisterIrq1intsType uint32

func (r *RegisterIrq1intsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIrq1intsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIrq1intsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIrq1intsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIrq1intsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIrq1intsFieldSm0rxnemptyShift = 0
	RegisterIrq1intsFieldSm0rxnemptyMask  = 0x1
)

func (r *RegisterIrq1intsType) GetSm0rxnempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intsFieldSm0rxnemptyMask) != 0
}

const (
	RegisterIrq1intsFieldSm1rxnemptyShift = 1
	RegisterIrq1intsFieldSm1rxnemptyMask  = 0x2
)

func (r *RegisterIrq1intsType) GetSm1rxnempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intsFieldSm1rxnemptyMask) != 0
}

const (
	RegisterIrq1intsFieldSm2rxnemptyShift = 2
	RegisterIrq1intsFieldSm2rxnemptyMask  = 0x4
)

func (r *RegisterIrq1intsType) GetSm2rxnempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intsFieldSm2rxnemptyMask) != 0
}

const (
	RegisterIrq1intsFieldSm3rxnemptyShift = 3
	RegisterIrq1intsFieldSm3rxnemptyMask  = 0x8
)

func (r *RegisterIrq1intsType) GetSm3rxnempty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intsFieldSm3rxnemptyMask) != 0
}

const (
	RegisterIrq1intsFieldSm0txnfullShift = 4
	RegisterIrq1intsFieldSm0txnfullMask  = 0x10
)

func (r *RegisterIrq1intsType) GetSm0txnfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intsFieldSm0txnfullMask) != 0
}

const (
	RegisterIrq1intsFieldSm1txnfullShift = 5
	RegisterIrq1intsFieldSm1txnfullMask  = 0x20
)

func (r *RegisterIrq1intsType) GetSm1txnfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intsFieldSm1txnfullMask) != 0
}

const (
	RegisterIrq1intsFieldSm2txnfullShift = 6
	RegisterIrq1intsFieldSm2txnfullMask  = 0x40
)

func (r *RegisterIrq1intsType) GetSm2txnfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intsFieldSm2txnfullMask) != 0
}

const (
	RegisterIrq1intsFieldSm3txnfullShift = 7
	RegisterIrq1intsFieldSm3txnfullMask  = 0x80
)

func (r *RegisterIrq1intsType) GetSm3txnfull() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intsFieldSm3txnfullMask) != 0
}

const (
	RegisterIrq1intsFieldSm0Shift = 8
	RegisterIrq1intsFieldSm0Mask  = 0x100
)

func (r *RegisterIrq1intsType) GetSm0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intsFieldSm0Mask) != 0
}

const (
	RegisterIrq1intsFieldSm1Shift = 9
	RegisterIrq1intsFieldSm1Mask  = 0x200
)

func (r *RegisterIrq1intsType) GetSm1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intsFieldSm1Mask) != 0
}

const (
	RegisterIrq1intsFieldSm2Shift = 10
	RegisterIrq1intsFieldSm2Mask  = 0x400
)

func (r *RegisterIrq1intsType) GetSm2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intsFieldSm2Mask) != 0
}

const (
	RegisterIrq1intsFieldSm3Shift = 11
	RegisterIrq1intsFieldSm3Mask  = 0x800
)

func (r *RegisterIrq1intsType) GetSm3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intsFieldSm3Mask) != 0
}

const (
	RegisterIrq1intsFieldSm4Shift = 12
	RegisterIrq1intsFieldSm4Mask  = 0x1000
)

func (r *RegisterIrq1intsType) GetSm4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intsFieldSm4Mask) != 0
}

const (
	RegisterIrq1intsFieldSm5Shift = 13
	RegisterIrq1intsFieldSm5Mask  = 0x2000
)

func (r *RegisterIrq1intsType) GetSm5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intsFieldSm5Mask) != 0
}

const (
	RegisterIrq1intsFieldSm6Shift = 14
	RegisterIrq1intsFieldSm6Mask  = 0x4000
)

func (r *RegisterIrq1intsType) GetSm6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intsFieldSm6Mask) != 0
}

const (
	RegisterIrq1intsFieldSm7Shift = 15
	RegisterIrq1intsFieldSm7Mask  = 0x8000
)

func (r *RegisterIrq1intsType) GetSm7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIrq1intsFieldSm7Mask) != 0
}
